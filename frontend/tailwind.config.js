/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  future: {
    hoverOnlyWhenSupported: true
  },
  theme: {
    extend: {
      colors: {
        // 主操作色 - 电光蓝 Electric Blue (DESIGN.md §2.4)
        primary: {
          50: '#EEF5FF',
          100: '#DCEAFF',
          200: '#B8D4FF',
          300: '#85B5FF',
          400: '#4D92FF',
          500: '#2A7DFF',
          600: '#0A6CFF',
          700: '#005CE6',
          800: '#004BBD',
          900: '#003D99',
          950: '#00255E'
        },
        // 中性辅助色 - Apple 浅色体系灰阶
        accent: {
          50: '#F5F5F7',
          100: '#F2F2F7',
          200: '#E5E5EA',
          300: '#D1D1D6',
          400: '#AEAEB2',
          500: '#8E8E93',
          600: '#6E6E73',
          700: '#48484A',
          800: '#2C2C2E',
          900: '#1D1D1F',
          950: '#000000'
        },
        // 兼容历史 dark-* 工具类引用（仅浅色模式，不启用 .dark）
        dark: {
          50: '#F5F5F7',
          100: '#F2F2F7',
          200: '#E5E5EA',
          300: '#D1D1D6',
          400: '#AEAEB2',
          500: '#8E8E93',
          600: '#6E6E73',
          700: '#48484A',
          800: '#2C2C2E',
          900: '#1D1D1F',
          950: '#000000'
        },
        // Apple 语义与栏目色
        apple: {
          canvas: '#FFFFFF',
          grouped: '#F2F2F7',
          band: '#F5F5F7',
          label: '#1D1D1F',
          blue: '#0A84FF',
          orange: '#FF9F0A',
          cyan: '#32ADE6',
          green: '#30D158',
          pink: '#FF375F',
          purple: '#BF5AF2',
          mint: '#00C7BE',
          yellow: '#FFCC00',
          indigo: '#5E5CE6',
          teal: '#30B0C7',
          red: '#FF3B30',
          gray: '#8E8E93'
        }
      },
      fontFamily: {
        sans: [
          '-apple-system',
          'BlinkMacSystemFont',
          'system-ui',
          '"PingFang SC"',
          '"Hiragino Sans GB"',
          '"Segoe UI"',
          'Roboto',
          '"Helvetica Neue"',
          '"Microsoft YaHei"',
          '"Noto Sans SC"',
          '"Noto Sans CJK SC"',
          'sans-serif'
        ],
        mono: ['ui-monospace', '"SF Mono"', 'SFMono-Regular', 'Menlo', 'Monaco', 'Consolas', 'monospace']
      },
      boxShadow: {
        glass: '0 2px 8px rgba(0, 0, 0, 0.06), 0 18px 48px rgba(0, 0, 0, 0.10)',
        'glass-sm': '0 1px 4px rgba(0, 0, 0, 0.05), 0 8px 20px rgba(0, 0, 0, 0.06)',
        card: '0 1px 2px rgba(0, 0, 0, 0.04), 0 8px 24px rgba(0, 0, 0, 0.05)',
        'card-hover': '0 4px 12px rgba(0, 0, 0, 0.06), 0 14px 32px rgba(0, 0, 0, 0.07)',
        overlay: '0 2px 8px rgba(0, 0, 0, 0.08), 0 24px 64px rgba(0, 0, 0, 0.18)',
        'inner-glow': 'inset 0 1px 0 rgba(255, 255, 255, 0.7)'
      },
      backgroundImage: {
        'gradient-radial': 'radial-gradient(var(--tw-gradient-stops))',
        'brand-spark':
          'linear-gradient(110deg, #00C2FF 0%, #2F6BFF 34%, #8A3FFC 66%, #FF4FA3 100%)',
        'gradient-glass':
          'linear-gradient(135deg, rgba(255,255,255,0.72) 0%, rgba(255,255,255,0.52) 100%)'
      },
      animation: {
        'fade-in': 'fadeIn 0.22s cubic-bezier(0.25, 1, 0.5, 1)',
        'slide-up': 'slideUp 0.34s cubic-bezier(0.32, 0.72, 0, 1)',
        'slide-down': 'slideDown 0.28s cubic-bezier(0.32, 0.72, 0, 1)',
        'slide-in-right': 'slideInRight 0.32s cubic-bezier(0.32, 0.72, 0, 1)',
        'scale-in': 'scaleIn 0.2s cubic-bezier(0.25, 1, 0.5, 1)',
        'pulse-slow': 'pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite',
        shimmer: 'shimmer 1.8s linear infinite'
      },
      keyframes: {
        fadeIn: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' }
        },
        slideUp: {
          '0%': { opacity: '0', transform: 'translateY(12px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' }
        },
        slideDown: {
          '0%': { opacity: '0', transform: 'translateY(-10px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' }
        },
        slideInRight: {
          '0%': { opacity: '0', transform: 'translateX(18px)' },
          '100%': { opacity: '1', transform: 'translateX(0)' }
        },
        scaleIn: {
          '0%': { opacity: '0', transform: 'scale(0.96)' },
          '100%': { opacity: '1', transform: 'scale(1)' }
        },
        shimmer: {
          '0%': { backgroundPosition: '-200% 0' },
          '100%': { backgroundPosition: '200% 0' }
        }
      },
      backdropBlur: {
        xs: '2px'
      },
      borderRadius: {
        '4xl': '2rem'
      }
    }
  },
  plugins: []
}
