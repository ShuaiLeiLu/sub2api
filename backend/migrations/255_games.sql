-- 255_games.sql
-- Built-in Games Hub (Gomoku, Go, Xiangqi, Junqi, Dou Dizhu):
-- leaderboards, match history, point rules, wallets, prizes, voucher codes, and anti-cheat score reviews.

CREATE SCHEMA IF NOT EXISTS wzq_private;
CREATE SCHEMA IF NOT EXISTS wzq_api;

CREATE TABLE IF NOT EXISTS wzq_private.ranked_matches (
    id text PRIMARY KEY,
    day date NOT NULL
);

CREATE TABLE IF NOT EXISTS wzq_private.daily_scores (
    day date NOT NULL,
    user_id bigint NOT NULL,
    name text NOT NULL,
    wins integer NOT NULL,
    losses integer NOT NULL,
    points bigint NOT NULL,
    PRIMARY KEY (day, user_id)
);

CREATE TABLE IF NOT EXISTS wzq_private.ddz_matches (
    id text PRIMARY KEY,
    day date NOT NULL
);

CREATE TABLE IF NOT EXISTS wzq_private.ddz_daily_scores (
    day date NOT NULL,
    user_id bigint NOT NULL,
    name text NOT NULL,
    games integer NOT NULL,
    wins integer NOT NULL,
    points bigint NOT NULL,
    PRIMARY KEY (day, user_id)
);

CREATE TABLE IF NOT EXISTS wzq_private.game_history (
    id text PRIMARY KEY,
    game text NOT NULL,
    room text,
    day date NOT NULL,
    started bigint NOT NULL DEFAULT 0,
    players jsonb NOT NULL DEFAULT '[]',
    mode text,
    instance text,
    status text NOT NULL DEFAULT 'active',
    ended bigint,
    result text
);
CREATE INDEX IF NOT EXISTS game_history_time ON wzq_private.game_history (day DESC, started DESC, id DESC);
CREATE INDEX IF NOT EXISTS game_history_room ON wzq_private.game_history (room, day DESC, started DESC, id DESC);

CREATE TABLE IF NOT EXISTS wzq_private.game_events (
    match_id text REFERENCES wzq_private.game_history(id),
    seq bigint NOT NULL,
    at_ms bigint NOT NULL,
    seat integer,
    action text NOT NULL,
    detail jsonb,
    PRIMARY KEY (match_id, seq)
);

CREATE TABLE IF NOT EXISTS wzq_private.game_point_rules (
    game text NOT NULL CHECK (game IN ('gomoku', 'go', 'xiangqi', 'junqi', 'ddz')),
    effective_at bigint NOT NULL,
    win_points integer NOT NULL CHECK (win_points >= 0),
    PRIMARY KEY (game, effective_at)
);
INSERT INTO wzq_private.game_point_rules (game, effective_at, win_points) VALUES
    ('gomoku', 0, 1),
    ('go', 0, 10),
    ('xiangqi', 0, 10),
    ('junqi', 0, 1),
    ('ddz', 0, 1)
ON CONFLICT DO NOTHING;

CREATE OR REPLACE VIEW wzq_private.combined_scores AS
SELECT day, user_id, max(name) AS name, sum(wins)::bigint AS wins,
    sum(losses)::bigint AS losses, sum(points)::bigint AS points
FROM (
    SELECT day, user_id, name, wins, losses, points FROM wzq_private.daily_scores
    UNION ALL
    SELECT day, user_id, name, wins, games - wins, points FROM wzq_private.ddz_daily_scores
) games
GROUP BY day, user_id;

CREATE TABLE IF NOT EXISTS wzq_private.wallets (
    user_id bigint PRIMARY KEY,
    balance bigint NOT NULL,
    name text,
    profile_at bigint
);

CREATE TABLE IF NOT EXISTS wzq_private.point_adjustments (
    user_id bigint NOT NULL REFERENCES wzq_private.wallets,
    request_id uuid NOT NULL,
    admin_id bigint NOT NULL,
    delta integer NOT NULL CHECK (delta <> 0),
    reason text NOT NULL CHECK (length(trim(reason)) BETWEEN 1 AND 200),
    balance bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (user_id, request_id)
);
CREATE INDEX IF NOT EXISTS point_adjustments_by_user ON wzq_private.point_adjustments(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS wzq_private.prizes (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 80),
    category text NOT NULL CHECK (length(trim(category)) BETWEEN 1 AND 40),
    description text NOT NULL CHECK (length(description) <= 500),
    cost integer NOT NULL CHECK (cost > 0),
    stock integer CHECK (stock >= 0),
    active boolean NOT NULL,
    version bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS wzq_private.redemptions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL,
    request_id uuid NOT NULL,
    prize_id integer NOT NULL REFERENCES wzq_private.prizes,
    name text NOT NULL,
    category text NOT NULL,
    cost integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    fulfilled_at timestamptz,
    UNIQUE(user_id, request_id)
);
CREATE INDEX IF NOT EXISTS redemptions_by_user ON wzq_private.redemptions(user_id, id DESC);

CREATE TABLE IF NOT EXISTS wzq_private.reward_codes (
    code text PRIMARY KEY CHECK (length(code) BETWEEN 1 AND 128 AND code !~ '[[:space:][:cntrl:]]'),
    prize_id integer NOT NULL REFERENCES wzq_private.prizes,
    redemption_id bigint UNIQUE REFERENCES wzq_private.redemptions
);
CREATE INDEX IF NOT EXISTS unused_reward_codes ON wzq_private.reward_codes(prize_id, code)
    WHERE redemption_id IS NULL;

CREATE TABLE IF NOT EXISTS wzq_private.score_checks (
    match_id text PRIMARY KEY REFERENCES wzq_private.game_history(id),
    finished_at bigint NOT NULL,
    players jsonb NOT NULL,
    board_winner integer,
    winners bigint[] NOT NULL,
    losers bigint[] NOT NULL,
    reasons text[] NOT NULL,
    approved boolean,
    reviewed_by bigint,
    reviewed_at timestamptz,
    evidence jsonb
);
CREATE INDEX IF NOT EXISTS score_checks_finished ON wzq_private.score_checks(finished_at);
CREATE INDEX IF NOT EXISTS score_checks_review ON wzq_private.score_checks((approved IS NOT NULL), finished_at)
    WHERE cardinality(reasons) > 0;

CREATE OR REPLACE FUNCTION wzq_private.credit_wallet() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE delta bigint;
BEGIN
    delta := NEW.points - coalesce(OLD.points, 0);
    INSERT INTO wzq_private.wallets AS w(user_id, balance, name) VALUES (NEW.user_id, delta, NEW.name)
    ON CONFLICT (user_id) DO UPDATE SET balance = w.balance + excluded.balance,
        name = CASE WHEN w.profile_at IS NULL THEN excluded.name ELSE w.name END;
    RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER wallet_credit AFTER INSERT OR UPDATE ON wzq_private.daily_scores
FOR EACH ROW EXECUTE FUNCTION wzq_private.credit_wallet();
CREATE OR REPLACE TRIGGER wallet_credit AFTER INSERT OR UPDATE ON wzq_private.ddz_daily_scores
FOR EACH ROW EXECUTE FUNCTION wzq_private.credit_wallet();

CREATE OR REPLACE FUNCTION wzq_private.game_win_points(p_game text, p_at bigint) RETURNS integer
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT win_points FROM wzq_private.game_point_rules
    WHERE game = p_game AND effective_at <= p_at ORDER BY effective_at DESC LIMIT 1
$$;

CREATE OR REPLACE FUNCTION wzq_private.record_board_match(
    p_id text, p_finished_at bigint, p_winner integer, p_players jsonb, p_game text
) RETURNS void LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    match_day date := (to_timestamp(p_finished_at / 1000.0) AT TIME ZONE 'Asia/Shanghai')::date;
    win_points integer := wzq_private.game_win_points(p_game, p_finished_at);
BEGIN
    IF win_points IS NULL OR p_id !~ '^[a-f0-9]{32}$' OR jsonb_array_length(p_players) <> 2
        OR p_winner NOT IN (1, 2) THEN
        RAISE EXCEPTION 'Invalid ranked board match';
    END IF;
    INSERT INTO wzq_private.ranked_matches(id, day) VALUES (p_id, match_day) ON CONFLICT DO NOTHING;
    IF NOT FOUND THEN RETURN; END IF;

    WITH results AS (
        SELECT (player->>'id')::bigint AS user_id, max(player->>'name') AS name,
            count(*) FILTER (WHERE seat = p_winner)::integer AS wins,
            count(*) FILTER (WHERE seat <> p_winner)::integer AS losses
        FROM jsonb_array_elements(p_players) WITH ORDINALITY AS seats(player, seat)
        WHERE player <> 'null'::jsonb GROUP BY (player->>'id')::bigint
    )
    INSERT INTO wzq_private.daily_scores AS s(day, user_id, name, wins, losses, points)
    SELECT match_day, user_id, name, wins, losses, wins::bigint * win_points FROM results ORDER BY user_id
    ON CONFLICT (day, user_id) DO UPDATE SET name = excluded.name, wins = s.wins + excluded.wins,
        losses = s.losses + excluded.losses, points = s.points + excluded.points;
END $$;

CREATE OR REPLACE FUNCTION wzq_private.record_ddz_match(
    p_id text, p_finished_at bigint, p_players jsonb, p_base_points integer
) RETURNS void LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    match_day date := (to_timestamp(p_finished_at) AT TIME ZONE 'Asia/Shanghai')::date;
BEGIN
    IF p_id !~ '^[a-f0-9]{32}$' OR jsonb_typeof(p_players) <> 'array'
        OR jsonb_array_length(p_players) <> 3
        OR EXISTS (
            SELECT 1 FROM jsonb_array_elements(p_players) AS players(player)
            WHERE player <> 'null'::jsonb
                AND (abs((player->>'delta')::bigint) > 128 OR (player->>'id')::bigint IS NULL)
        ) THEN
        RAISE EXCEPTION 'Invalid ranked dou dizhu match';
    END IF;

    INSERT INTO wzq_private.ddz_matches (id, day) VALUES (p_id, match_day)
    ON CONFLICT (id) DO NOTHING;
    IF NOT FOUND THEN
        RETURN;
    END IF;

    INSERT INTO wzq_private.ddz_daily_scores AS scores (day, user_id, name, games, wins, points)
    SELECT match_day, (player->>'id')::bigint, max(player->>'name'), count(*)::integer,
        count(*) FILTER (WHERE (player->>'won')::boolean)::integer,
        sum(CASE WHEN (player->>'won')::boolean
            THEN greatest((player->>'delta')::bigint, 0) * p_base_points ELSE 0 END)
    FROM jsonb_array_elements(p_players) AS players(player)
    WHERE player <> 'null'::jsonb
    GROUP BY (player->>'id')::bigint
    ORDER BY (player->>'id')::bigint
    ON CONFLICT (day, user_id) DO UPDATE SET
        name = EXCLUDED.name,
        games = scores.games + EXCLUDED.games,
        wins = scores.wins + EXCLUDED.wins,
        points = scores.points + EXCLUDED.points;
END $$;

CREATE OR REPLACE FUNCTION wzq_api.save_game_events(p_events jsonb) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE e jsonb; m jsonb;
BEGIN
    FOR e IN SELECT value FROM jsonb_array_elements(p_events) LOOP
        m := e->'match';
        INSERT INTO wzq_private.game_history(id, game, room, day, started, players, mode, instance)
        VALUES(m->>'id', m->>'game', m->>'room',
            (to_timestamp((m->>'start')::bigint / 1000.0) AT TIME ZONE 'Asia/Shanghai')::date,
            (m->>'start')::bigint, m->'players', m->>'mode', m->>'instance')
        ON CONFLICT (id) DO UPDATE SET room = excluded.room, started = excluded.started, day = excluded.day,
            players = excluded.players, mode = excluded.mode, instance = excluded.instance, status = 'active'
        WHERE game_history.status = 'legacy';
        INSERT INTO wzq_private.game_events(match_id, seq, at_ms, seat, action, detail)
        VALUES(m->>'id', (e->>'seq')::bigint, (e->>'at')::bigint, (e->>'seat')::integer, e->>'action', e->'detail')
        ON CONFLICT DO NOTHING;
        IF e->>'status' IS NOT NULL THEN
            UPDATE wzq_private.game_history SET status = e->>'status', result = e->>'action', ended = (e->>'at')::bigint
            WHERE id = m->>'id';
        END IF;
    END LOOP;
END $$;

CREATE OR REPLACE FUNCTION wzq_private.save_history_batch(p_events jsonb) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE e jsonb;
BEGIN
    PERFORM wzq_api.save_game_events(jsonb_path_query_array(p_events, '$[*] ? (exists(@.match))'));
    FOR e IN SELECT value FROM jsonb_array_elements(p_events) WHERE value ? 'account' LOOP
        INSERT INTO wzq_private.wallets AS w(user_id, balance, name, profile_at)
            VALUES ((e->'account'->>'id')::bigint, 0, e->'account'->>'name', (e->>'at')::bigint)
        ON CONFLICT (user_id) DO UPDATE SET name = excluded.name, profile_at = excluded.profile_at
        WHERE w.profile_at IS NULL OR w.profile_at < excluded.profile_at;
    END LOOP;
END $$;

CREATE OR REPLACE FUNCTION wzq_private.credit_checked_match(p_id text) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    score wzq_private.score_checks%ROWTYPE;
    game text;
BEGIN
    SELECT * INTO STRICT score FROM wzq_private.score_checks WHERE match_id = p_id;
    SELECT h.game INTO STRICT game FROM wzq_private.game_history h WHERE h.id = p_id;
    IF game = 'ddz' THEN
        PERFORM wzq_private.record_ddz_match(p_id, score.finished_at / 1000, score.players,
            wzq_private.game_win_points('ddz', score.finished_at));
    ELSE
        PERFORM wzq_private.record_board_match(p_id, score.finished_at, score.board_winner, score.players, game);
    END IF;
END $$;

CREATE OR REPLACE FUNCTION wzq_api.save_scored_events(p_events jsonb) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    e jsonb;
    v_id text;
    game text;
    finished bigint;
    seconds_played bigint;
    board_winner integer;
    landlord integer;
    winning_seat integer;
    players jsonb;
    winners bigint[];
    losers bigint[];
    duplicate_account boolean;
    reasons text[];
    repeat_pairs jsonb;
    win_bursts jsonb;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('wzq.score_checks'));
    PERFORM wzq_private.save_history_batch(p_events);
    FOR e IN SELECT value FROM jsonb_array_elements(p_events)
        WHERE value->>'status' = 'finished' AND value ? 'rankedPlayers'
        ORDER BY (value->>'at')::bigint LOOP
        v_id := e->'match'->>'id';
        game := e->'match'->>'game';
        IF EXISTS (SELECT FROM wzq_private.score_checks s WHERE s.match_id = v_id)
            OR EXISTS (SELECT FROM wzq_private.ranked_matches r WHERE r.id = v_id)
            OR EXISTS (SELECT FROM wzq_private.ddz_matches d WHERE d.id = v_id) THEN
            CONTINUE;
        END IF;
        IF EXISTS (SELECT FROM jsonb_array_elements(e->'rankedPlayers') p WHERE p->>'id' IS NULL) THEN
            CONTINUE;
        END IF;

        finished := (e->>'at')::bigint;
        seconds_played := (finished - (e->'match'->>'start')::bigint) / 1000;
        board_winner := (e->'detail'->>'winner')::integer;
        landlord := (e->'detail'->>'landlord')::integer;
        winning_seat := (e->'detail'->>'winnerSeat')::integer;
        IF game <> 'ddz' AND board_winner IS NULL THEN CONTINUE; END IF;

        SELECT jsonb_agg(player || jsonb_build_object('won', won, 'delta', e->'detail'->'deltas'->(seat::int - 1)) ORDER BY seat),
            array_agg(id) FILTER (WHERE won), array_agg(id) FILTER (WHERE NOT won), count(*) <> count(DISTINCT id)
        INTO players, winners, losers, duplicate_account
        FROM (
            SELECT player, seat, (player->>'id')::bigint AS id,
                CASE WHEN game = 'ddz' THEN (seat - 1 = landlord) = (winning_seat = landlord) ELSE seat = board_winner END AS won
            FROM jsonb_array_elements(e->'rankedPlayers') WITH ORDINALITY AS p(player, seat)
        ) seats;
        IF winners IS NULL OR losers IS NULL THEN CONTINUE; END IF;

        reasons := ARRAY[]::text[];
        repeat_pairs := NULL;
        win_bursts := NULL;
        IF duplicate_account THEN
            reasons := ARRAY['duplicate_account'];
        ELSE
            IF seconds_played < 90 AND e->'detail'->>'reason' IN ('resign', 'left', 'timeout') THEN
                reasons := array_append(reasons, 'early_finish');
            END IF;
            IF game = 'go' AND e->'detail'->>'reason' = 'score'
                AND coalesce((e->'detail'->>'placements')::integer < 8, seconds_played < 90) THEN
                reasons := array_append(reasons, 'few_go_moves');
            END IF;
            SELECT jsonb_agg(jsonb_build_object('winner', winner::text, 'opponent', opponent::text, 'matches', matches)
                ORDER BY winner, opponent) INTO repeat_pairs FROM (
                SELECT w AS winner, l AS opponent, count(*) + 1 AS matches
                FROM unnest(winners) w CROSS JOIN unnest(losers) l
                JOIN wzq_private.score_checks s ON s.winners @> ARRAY[w] AND s.losers @> ARRAY[l]
                WHERE s.finished_at BETWEEN finished - 86400000 AND finished + 86400000
                    AND s.approved IS DISTINCT FROM false
                GROUP BY w, l HAVING count(*) >= 5
            ) pairs;
            IF repeat_pairs IS NOT NULL THEN
                reasons := array_append(reasons, 'repeat_opponent');
            END IF;
            SELECT jsonb_agg(jsonb_build_object('winner', winner::text, 'matches', matches)
                ORDER BY winner) INTO win_bursts FROM (
                SELECT w AS winner, count(*) + 1 AS matches
                FROM unnest(winners) w JOIN wzq_private.score_checks s ON s.winners @> ARRAY[w]
                WHERE s.finished_at BETWEEN finished - 1800000 AND finished + 1800000
                    AND s.approved IS DISTINCT FROM false
                GROUP BY w HAVING count(*) >= 12
            ) bursts;
            IF win_bursts IS NOT NULL THEN
                reasons := array_append(reasons, 'many_wins');
            END IF;
        END IF;

        INSERT INTO wzq_private.score_checks (match_id, finished_at, players, board_winner, winners, losers, reasons, evidence, approved)
        VALUES (v_id, finished, players, board_winner, winners, losers, reasons,
            CASE WHEN repeat_pairs IS NOT NULL OR win_bursts IS NOT NULL THEN
                jsonb_build_object('repeatPairs', repeat_pairs, 'winBursts', win_bursts) END,
            CASE WHEN duplicate_account THEN false WHEN cardinality(reasons) = 0 THEN true END);
        IF cardinality(reasons) = 0 THEN PERFORM wzq_private.credit_checked_match(v_id); END IF;
    END LOOP;
END $$;

CREATE OR REPLACE FUNCTION wzq_api.game_point_rules() RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT jsonb_object_agg(game, win_points) FROM (
        SELECT DISTINCT ON (game) game, win_points FROM wzq_private.game_point_rules
        ORDER BY game, effective_at DESC
    ) rules
$$;

CREATE OR REPLACE FUNCTION wzq_api.save_game_point_rule(p_game text, p_points integer) RETURNS jsonb
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF p_game IS NULL OR p_game NOT IN ('gomoku', 'go', 'xiangqi', 'junqi', 'ddz')
        OR p_points IS NULL OR p_points < 0 THEN
        RETURN '{"error":"请选择游戏并输入非负整数积分。"}';
    END IF;
    PERFORM pg_advisory_xact_lock(hashtext('wzq.score_checks'));
    INSERT INTO wzq_private.game_point_rules VALUES
        (p_game, floor(extract(epoch FROM clock_timestamp()) * 1000)::bigint, p_points)
    ON CONFLICT (game, effective_at) DO UPDATE SET win_points = excluded.win_points;
    RETURN '{"ok":true}';
END $$;

CREATE OR REPLACE FUNCTION wzq_api.point_users(p_search text, p_after bigint) RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT coalesce(jsonb_agg(jsonb_build_object('id', user_id, 'name', name, 'balance', balance::text)
        ORDER BY user_id), '[]'::jsonb) FROM (
        SELECT user_id, name, balance FROM wzq_private.wallets
        WHERE user_id > coalesce(p_after, 0) AND (p_search = '' OR user_id::text = p_search
            OR strpos(lower(coalesce(name, '')), lower(p_search)) > 0)
        ORDER BY user_id LIMIT 26
    ) page
$$;

CREATE OR REPLACE FUNCTION wzq_api.point_adjustments(p_user bigint) RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT coalesce(jsonb_agg((to_jsonb(recent) - 'request_id') || jsonb_build_object('balance', balance::text)
        ORDER BY created_at DESC, request_id DESC), '[]'::jsonb) FROM (
        SELECT admin_id, delta, reason, balance, created_at, request_id FROM wzq_private.point_adjustments
        WHERE user_id = p_user ORDER BY created_at DESC, request_id DESC LIMIT 20
    ) recent
$$;

CREATE OR REPLACE FUNCTION wzq_api.adjust_points(
    p_user bigint, p_admin bigint, p_request uuid, p_delta integer, p_reason text
) RETURNS jsonb LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    available bigint;
    saved wzq_private.point_adjustments;
BEGIN
    IF p_admin IS NULL OR p_admin <= 0 OR p_request IS NULL OR p_delta IS NULL OR p_delta = 0
        OR p_reason IS NULL OR length(trim(p_reason)) NOT BETWEEN 1 AND 200 THEN
        RETURN '{"error":"请输入非零整数积分和调整原因。"}';
    END IF;
    SELECT balance INTO available FROM wzq_private.wallets WHERE user_id = p_user FOR UPDATE;
    IF NOT FOUND THEN RETURN '{"error":"找不到这个平台用户。"}'; END IF;
    SELECT * INTO saved FROM wzq_private.point_adjustments WHERE user_id = p_user AND request_id = p_request;
    IF FOUND THEN
        IF saved.admin_id <> p_admin OR saved.delta <> p_delta OR saved.reason <> trim(p_reason) THEN
            RETURN '{"error":"这次调整与已提交的记录不一致。"}';
        END IF;
        RETURN jsonb_build_object('balance', saved.balance::text);
    END IF;
    IF p_delta < 0 AND available < -(p_delta::bigint) THEN
        RETURN '{"error":"该用户的可用积分不足，无法扣除。"}';
    END IF;
    available := available + p_delta;
    UPDATE wzq_private.wallets SET balance = available WHERE user_id = p_user;
    INSERT INTO wzq_private.point_adjustments(user_id, request_id, admin_id, delta, reason, balance)
        VALUES (p_user, p_request, p_admin, p_delta, trim(p_reason), available);
    RETURN jsonb_build_object('balance', available::text);
END $$;

CREATE OR REPLACE FUNCTION wzq_api.daily_leaderboard(p_viewer bigint) RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    WITH today AS (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Shanghai')::date AS day),
    ranked AS (
        SELECT s.*, wins + losses AS games, row_number() OVER (ORDER BY points DESC, wins DESC, user_id) AS rank
        FROM wzq_private.combined_scores s JOIN today USING (day)
    ), rows AS (SELECT user_id, rank, to_jsonb(ranked) - 'day' - 'user_id' AS payload FROM ranked)
    SELECT jsonb_build_object('day', (SELECT day FROM today),
        'entries', coalesce((SELECT jsonb_agg(payload ORDER BY rank) FROM rows WHERE rank <= 20), '[]'::jsonb),
        'you', (SELECT payload FROM rows WHERE user_id = p_viewer))
$$;

CREATE OR REPLACE FUNCTION wzq_api.previous_day_champion() RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    WITH calendar AS (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Shanghai')::date AS today)
    SELECT jsonb_build_object('day', today - 1,
        'validUntil', extract(epoch FROM ((today + 1)::timestamp AT TIME ZONE 'Asia/Shanghai'))::bigint,
        'winner', (SELECT jsonb_build_object('name', name, 'points', points) FROM wzq_private.combined_scores
            WHERE day = today - 1 ORDER BY points DESC, wins DESC, user_id LIMIT 1))
    FROM calendar
$$;

CREATE OR REPLACE FUNCTION wzq_api.list_game_history(
    p_instance text, p_game text, p_room text, p_day text, p_before text
) RETURNS jsonb LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT coalesce(jsonb_agg(to_jsonb(page) ORDER BY day DESC, started DESC, id DESC), '[]')
    FROM (
        SELECT id, game, room, day, started, players, mode, ended, result,
            CASE WHEN status = 'active' AND instance <> p_instance THEN 'interrupted' ELSE status END AS status
        FROM wzq_private.game_history
        WHERE (p_game IS NULL OR game = p_game) AND (p_room IS NULL OR room = p_room)
            AND (p_day IS NULL OR day = p_day::date)
            AND (p_before IS NULL OR (day, started, id) < (SELECT day, started, id FROM wzq_private.game_history WHERE id = p_before))
        ORDER BY day DESC, started DESC, id DESC LIMIT 26
    ) AS page;
$$;

CREATE OR REPLACE FUNCTION wzq_api.game_history_detail(p_id text, p_instance text)
RETURNS jsonb LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT (to_jsonb(m) - 'instance') || jsonb_build_object(
        'status', CASE WHEN status = 'active' AND instance <> p_instance THEN 'interrupted' ELSE status END,
        'events', (SELECT coalesce(jsonb_agg(to_jsonb(e) - 'match_id' ORDER BY seq), '[]')
                   FROM wzq_private.game_events e WHERE match_id = m.id))
    FROM wzq_private.game_history m WHERE id = p_id;
$$;

CREATE OR REPLACE FUNCTION wzq_api.prize_catalog(p_user bigint, p_admin boolean) RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT jsonb_build_object('balance', CASE WHEN p_user IS NOT NULL THEN
        coalesce((SELECT balance FROM wzq_private.wallets WHERE user_id = p_user), 0) END,
        'prizes', coalesce((SELECT jsonb_agg(to_jsonb(p) || jsonb_build_object('stock',
            CASE WHEN p.category = '兑换券' THEN (
                SELECT count(*) FROM wzq_private.reward_codes c WHERE c.prize_id = p.id AND c.redemption_id IS NULL
            ) ELSE p.stock END) ORDER BY active DESC, id)
            FROM wzq_private.prizes p WHERE active OR p_admin), '[]'::jsonb))
$$;

CREATE OR REPLACE FUNCTION wzq_api.reward_orders(p_user bigint, p_before bigint) RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT coalesce(jsonb_agg(to_jsonb(o) || jsonb_strip_nulls(jsonb_build_object('code', c.code))
        ORDER BY o.id DESC), '[]'::jsonb) FROM (
        SELECT id, user_id, name, category, cost, created_at, fulfilled_at FROM wzq_private.redemptions
        WHERE (p_user IS NULL OR user_id = p_user) AND (p_before IS NULL OR id < p_before)
        ORDER BY id DESC LIMIT 26
    ) o
    LEFT JOIN wzq_private.reward_codes c ON o.id = c.redemption_id AND p_user IS NOT NULL
$$;

CREATE OR REPLACE FUNCTION wzq_api.save_prize_with_codes(
    p_id integer, p_version bigint, p_name text, p_category text,
    p_description text, p_cost integer, p_stock integer, p_active boolean, p_codes text[]
) RETURNS jsonb LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    saved_prize integer := p_id;
    imported integer := 0;
    new_category text := trim(p_category);
BEGIN
    IF coalesce(cardinality(p_codes), 0) > 200 OR EXISTS (
        SELECT 1 FROM unnest(p_codes) AS c(code)
        WHERE code IS NULL OR length(code) NOT BETWEEN 1 AND 128 OR code ~ '[[:space:][:cntrl:]]'
    ) THEN RETURN '{"error":"每次最多录入 200 个兑换码。每行一个，每个最多 128 字符。"}'; END IF;
    IF cardinality(p_codes) > 0 AND new_category <> '兑换券' THEN
        RETURN '{"error":"只有兑换券类型可以录入兑换码。"}';
    END IF;
    IF p_id IS NULL THEN
        INSERT INTO wzq_private.prizes(name, category, description, cost, stock, active)
            VALUES (trim(p_name), new_category, p_description, p_cost,
                    CASE WHEN new_category <> '兑换券' THEN p_stock END, p_active) RETURNING id INTO saved_prize;
    ELSE
        PERFORM 1 FROM wzq_private.prizes WHERE id = p_id AND version = p_version FOR UPDATE;
        IF NOT FOUND THEN RETURN '{"error":"奖品已发生变化，请刷新后重新编辑。"}'; END IF;
        IF new_category <> '兑换券' AND (
            EXISTS (SELECT 1 FROM wzq_private.reward_codes c WHERE c.prize_id = p_id AND c.redemption_id IS NULL)
            OR EXISTS (SELECT 1 FROM wzq_private.redemptions r
                       WHERE r.prize_id = p_id AND r.category = '兑换券' AND r.fulfilled_at IS NULL)
        ) THEN RETURN '{"error":"还有兑换码库存或待发放订单，请保留兑换券类型。"}'; END IF;
        UPDATE wzq_private.prizes SET name = trim(p_name), category = new_category, description = p_description,
            stock = CASE WHEN new_category <> '兑换券' THEN p_stock END, cost = p_cost, active = p_active,
            version = version + 1 WHERE id = p_id;
    END IF;
    IF cardinality(p_codes) > 0 THEN
        INSERT INTO wzq_private.reward_codes(code, prize_id)
            SELECT code, saved_prize FROM unnest(p_codes) AS c(code) ORDER BY code ON CONFLICT (code) DO NOTHING;
        GET DIAGNOSTICS imported = ROW_COUNT;

        WITH waiting AS (
            SELECT r.id, row_number() OVER (ORDER BY r.id) AS position FROM wzq_private.redemptions r
            WHERE r.prize_id = saved_prize AND r.category = '兑换券' AND r.fulfilled_at IS NULL
        ), available_codes AS (
            SELECT c.code, row_number() OVER (ORDER BY c.code) AS position FROM wzq_private.reward_codes c
            WHERE c.prize_id = saved_prize AND c.redemption_id IS NULL
        ), assigned AS (
            UPDATE wzq_private.reward_codes c SET redemption_id = w.id
            FROM waiting w JOIN available_codes a USING (position) WHERE c.code = a.code RETURNING c.redemption_id
        )
        UPDATE wzq_private.redemptions r SET fulfilled_at = now() FROM assigned a WHERE r.id = a.redemption_id;
    END IF;
    RETURN jsonb_build_object('ok', true, 'imported', imported);
END $$;

CREATE OR REPLACE FUNCTION wzq_api.redeem_prize(p_user bigint, p_request uuid, p_prize integer, p_cost integer)
RETURNS jsonb LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    prize wzq_private.prizes;
    receipt wzq_private.redemptions;
    available bigint;
    voucher_code text;
BEGIN
    SELECT balance INTO available FROM wzq_private.wallets WHERE user_id = p_user FOR UPDATE;
    IF NOT FOUND THEN RETURN '{"error":"可用积分不足。"}'; END IF;
    SELECT * INTO receipt FROM wzq_private.redemptions WHERE user_id = p_user AND request_id = p_request;
    IF FOUND THEN
        IF receipt.prize_id <> p_prize OR receipt.cost <> p_cost THEN RETURN '{"error":"兑换请求与原订单不符。"}'; END IF;
        RETURN jsonb_build_object('id', receipt.id);
    END IF;
    SELECT * INTO prize FROM wzq_private.prizes WHERE id = p_prize FOR UPDATE;
    IF NOT FOUND OR NOT prize.active THEN RETURN '{"error":"奖品已下架。"}'; END IF;
    IF prize.cost <> p_cost THEN RETURN '{"error":"兑换积分已调整，请核对新价格。"}'; END IF;
    IF prize.category = '兑换券' THEN
        SELECT code INTO voucher_code FROM wzq_private.reward_codes
        WHERE prize_id = p_prize AND redemption_id IS NULL ORDER BY code LIMIT 1;
        IF NOT FOUND THEN RETURN '{"error":"兑换码已领完，请等待补充。"}'; END IF;
    ELSIF prize.stock = 0 THEN RETURN '{"error":"奖品已兑完。"}';
    END IF;
    IF available < prize.cost THEN RETURN '{"error":"可用积分不足。"}'; END IF;
    UPDATE wzq_private.wallets SET balance = balance - prize.cost WHERE user_id = p_user;
    INSERT INTO wzq_private.redemptions(user_id, request_id, prize_id, name, category, cost, fulfilled_at)
        VALUES(p_user, p_request, prize.id, prize.name, prize.category, prize.cost,
               CASE WHEN voucher_code IS NOT NULL THEN now() END) RETURNING * INTO receipt;
    IF voucher_code IS NOT NULL THEN
        UPDATE wzq_private.reward_codes SET redemption_id = receipt.id WHERE code = voucher_code;
    ELSIF prize.stock IS NOT NULL THEN
        UPDATE wzq_private.prizes SET stock = stock - 1, version = version + 1 WHERE id = p_prize;
    END IF;
    RETURN jsonb_build_object('id', receipt.id);
END $$;

CREATE OR REPLACE FUNCTION wzq_api.fulfill_reward(p_id bigint) RETURNS jsonb
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    UPDATE wzq_private.redemptions SET fulfilled_at = coalesce(fulfilled_at, now()) WHERE id = p_id AND category <> '兑换券';
    IF NOT FOUND THEN RETURN '{"error":"找不到可手动发放的订单。兑换券请在奖品设置中录入兑换码。"}'; END IF;
    RETURN '{"ok":true}';
END $$;

CREATE OR REPLACE FUNCTION wzq_api.score_reviews() RETURNS jsonb
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT coalesce(jsonb_agg(jsonb_build_object(
        'id', s.match_id, 'game', h.game, 'room', h.room, 'finishedAt', s.finished_at,
        'seconds', greatest(0, (s.finished_at - h.started) / 1000), 'players', (
            SELECT jsonb_agg(jsonb_build_object('id', player->>'id', 'name', player->>'name', 'won', player->'won') ORDER BY seat)
            FROM jsonb_array_elements(s.players) WITH ORDINALITY AS p(player, seat)
        ), 'reasons', s.reasons, 'evidence', s.evidence, 'approved', s.approved
    ) ORDER BY s.approved IS NOT NULL, s.finished_at DESC, s.match_id), '[]'::jsonb)
    FROM (
        (SELECT * FROM wzq_private.score_checks WHERE cardinality(reasons) > 0 AND approved IS NULL
            ORDER BY finished_at, match_id LIMIT 25)
        UNION ALL
        (SELECT * FROM wzq_private.score_checks WHERE cardinality(reasons) > 0 AND approved IS NOT NULL
            ORDER BY finished_at DESC, match_id LIMIT 25)
    ) s JOIN wzq_private.game_history h ON h.id = s.match_id;
$$;

CREATE OR REPLACE FUNCTION wzq_api.review_score(p_id text, p_admin bigint, p_approve boolean) RETURNS jsonb
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('wzq.score_checks'));
    UPDATE wzq_private.score_checks
    SET approved = p_approve, reviewed_by = p_admin, reviewed_at = statement_timestamp()
    WHERE match_id = p_id AND approved IS NULL AND p_admin IS NOT NULL AND p_approve IS NOT NULL;
    IF FOUND THEN
        IF p_approve THEN PERFORM wzq_private.credit_checked_match(p_id); END IF;
    ELSIF NOT EXISTS (SELECT FROM wzq_private.score_checks WHERE match_id = p_id
        AND reviewed_by IS NOT NULL AND approved = p_approve) THEN
        RETURN jsonb_build_object('error', '这局积分已处理或无法复核。');
    END IF;
    RETURN jsonb_build_object('approved', p_approve);
END $$;
