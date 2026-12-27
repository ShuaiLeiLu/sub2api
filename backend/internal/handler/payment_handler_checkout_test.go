package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

type checkoutSettingRepoStub struct {
	values map[string]string
}

func (s *checkoutSettingRepoStub) Get(_ context.Context, key string) (*service.Setting, error) {
	return &service.Setting{Key: key, Value: s.values[key]}, nil
}

func (s *checkoutSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	return s.values[key], nil
}

func (s *checkoutSettingRepoStub) Set(_ context.Context, key, value string) error {
	if s.values == nil {
		s.values = map[string]string{}
	}
	s.values[key] = value
	return nil
}

func (s *checkoutSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (s *checkoutSettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	if s.values == nil {
		s.values = map[string]string{}
	}
	for k, v := range settings {
		s.values[k] = v
	}
	return nil
}

func (s *checkoutSettingRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(s.values))
	for k, v := range s.values {
		out[k] = v
	}
	return out, nil
}

func (s *checkoutSettingRepoStub) Delete(_ context.Context, key string) error {
	delete(s.values, key)
	return nil
}

func TestApplyGlobalRechargeBounds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		methodMin float64
		methodMax float64
		cfgMin    float64
		cfgMax    float64
		wantMin   float64
		wantMax   float64
	}{
		{
			name:      "unlimited methods adopt configured global bounds",
			methodMin: 0, methodMax: 0,
			cfgMin: 1, cfgMax: 500,
			wantMin: 1, wantMax: 500,
		},
		{
			name:      "stricter global config tightens method bounds",
			methodMin: 10, methodMax: 1000,
			cfgMin: 50, cfgMax: 500,
			wantMin: 50, wantMax: 500,
		},
		{
			name:      "stricter method bounds win over looser global config",
			methodMin: 20, methodMax: 300,
			cfgMin: 10, cfgMax: 500,
			wantMin: 20, wantMax: 300,
		},
		{
			name:      "unlimited global config preserves method bounds",
			methodMin: 5, methodMax: 200,
			cfgMin: 0, cfgMax: 0,
			wantMin: 5, wantMax: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotMin, gotMax := applyGlobalRechargeBounds(tt.methodMin, tt.methodMax, tt.cfgMin, tt.cfgMax)
			require.Equal(t, tt.wantMin, gotMin)
			require.Equal(t, tt.wantMax, gotMax)
		})
	}
}

func TestGetCheckoutInfoReturnsConfiguredRechargeBounds(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		instanceLimits string
		settings       map[string]string
		wantGlobalMin  float64
		wantGlobalMax  float64
		wantMinAmount  float64
		wantMaxAmount  float64
		wantMethodMax  float64
	}{
		{
			name:           "provider instance without limits uses global max_amount",
			instanceLimits: "",
			settings: map[string]string{
				service.SettingMinRechargeAmount: "10",
				service.SettingMaxRechargeAmount: "500",
			},
			wantGlobalMin: 10,
			wantGlobalMax: 500,
			wantMinAmount: 10,
			wantMaxAmount: 500,
			wantMethodMax: 0,
		},
		{
			name:           "stricter provider limits narrow global range while preserving config limits",
			instanceLimits: `{"alipay":{"singleMin":20,"singleMax":300}}`,
			settings: map[string]string{
				service.SettingMinRechargeAmount: "10",
				service.SettingMaxRechargeAmount: "500",
			},
			wantGlobalMin: 20,
			wantGlobalMax: 300,
			wantMinAmount: 10,
			wantMaxAmount: 500,
			wantMethodMax: 300,
		},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := sql.Open("sqlite", "file:checkout_bounds_"+string(rune('a'+i))+"?mode=memory&cache=shared")
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })

			_, err = db.Exec("PRAGMA foreign_keys = ON")
			require.NoError(t, err)

			drv := entsql.OpenDB(dialect.SQLite, db)
			client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
			t.Cleanup(func() { _ = client.Close() })

			_, err = client.PaymentProviderInstance.Create().
				SetProviderKey(payment.TypeAlipay).
				SetName("Official Alipay").
				SetConfig("{}").
				SetSupportedTypes("alipay").
				SetLimits(tt.instanceLimits).
				SetEnabled(true).
				Save(context.Background())
			require.NoError(t, err)

			cfgSvc := service.NewPaymentConfigService(client, &checkoutSettingRepoStub{values: tt.settings}, nil)
			h := NewPaymentHandler(nil, cfgSvc, nil)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/payment/checkout-info", nil)

			h.GetCheckoutInfo(c)

			require.Equal(t, http.StatusOK, w.Code)
			var body struct {
				Code int                  `json:"code"`
				Data checkoutInfoResponse `json:"data"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			require.Equal(t, tt.wantGlobalMin, body.Data.GlobalMin)
			require.Equal(t, tt.wantGlobalMax, body.Data.GlobalMax)
			require.Equal(t, tt.wantMinAmount, body.Data.MinAmount)
			require.Equal(t, tt.wantMaxAmount, body.Data.MaxAmount)
			require.Contains(t, body.Data.Methods, payment.TypeAlipay)
			require.Equal(t, tt.wantMethodMax, body.Data.Methods[payment.TypeAlipay].SingleMax)
		})
	}
}
