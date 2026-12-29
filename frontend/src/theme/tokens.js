export const colors = {
  brand: '#1769AA',
  brandHover: '#1B7CC5',
  pageBackground: '#F5F7FA',
  surface: '#FFFFFF',
  surfaceMuted: '#FAFBFC',
  textPrimary: '#1F2933',
  textSecondary: '#667085',
  border: '#E4E7EC',
  success: '#12A150',
  warning: '#F79009',
  danger: '#D92D20',
  info: '#1769AA',
};

export const spacing = {
  xs: 4,
  sm: 8,
  md: 16,
  lg: 24,
  xl: 32,
};

export const radii = { sm: 4, md: 8, lg: 12 };

export const shadows = {
  card: '0 1px 2px rgba(16, 24, 40, 0.05)',
  raised: '0 8px 24px rgba(16, 24, 40, 0.08)',
};

export const typography = {
  metric: 30,
  section: 16,
  body: 14,
  caption: 13,
};

export const antdTheme = {
  token: {
    colorPrimary: colors.brand,
    colorInfo: colors.brand,
    colorSuccess: colors.success,
    colorWarning: colors.warning,
    colorError: colors.danger,
    colorText: colors.textPrimary,
    colorTextSecondary: colors.textSecondary,
    colorBorder: colors.border,
    colorBorderSecondary: colors.border,
    colorBgLayout: colors.pageBackground,
    borderRadius: radii.md,
    fontSize: typography.body,
    fontFamily: "'Inter', 'PingFang SC', 'Microsoft YaHei', sans-serif",
    boxShadow: shadows.card,
  },
  components: {
    Layout: {
      headerBg: colors.surface,
      headerHeight: 64,
      siderBg: '#101828',
      bodyBg: colors.pageBackground,
    },
    Menu: {
      darkItemBg: '#101828',
      darkItemSelectedBg: colors.brand,
      itemHeight: 44,
    },
    Card: {
      colorBgContainer: colors.surface,
      borderRadiusLG: radii.md,
      boxShadowTertiary: shadows.card,
    },
    Button: {
      controlHeight: 36,
      fontWeight: 500,
    },
    Table: {
      headerBg: colors.surfaceMuted,
      headerColor: colors.textSecondary,
      rowHoverBg: '#F8FAFC',
      borderColor: colors.border,
    },
    Tabs: {
      horizontalItemPadding: '10px 16px',
    },
    Statistic: {
      contentFontSize: typography.metric,
    },
  },
};
