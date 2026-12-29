import type { ThemeConfig } from 'antd';
import type { MigrationTaskStatus } from './types/migration';

export const COLORS = {
  primary: '#165DFF',
  primaryHover: '#4080FF',
  primaryActive: '#0E42D2',
  primarySoft: '#E8F3FF',
  bgCanvas: '#F4F6F9',
  bgSurface: '#FFFFFF',
  bgSubtle: '#F7F8FA',
  border: '#E5E8EF',
  borderSubtle: '#F0F2F5',
  textPrimary: '#1D2129',
  textSecondary: '#4E5969',
  textTertiary: '#86909C',
  success: '#00B42A',
  successSoft: '#E8FFEA',
  danger: '#F53F3F',
  dangerSoft: '#FFECE8',
  warning: '#FF7D00',
  warningSoft: '#FFF7E8',
  purple: '#722ED1',
  purpleSoft: '#F5E8FF',
  cyan: '#0FC6C2',
  cyanSoft: '#E8FFFB',
};

export const STAGE_STYLE: Record<
  MigrationTaskStatus,
  {
    shortTitle: string;
    code: string;
    desc: string;
    dotColor: string;
    bgColor: string;
    textColor: string;
    phase: 'prepare' | 'validate' | 'golive' | 'decommission';
  }
> = {
  1: {
    shortTitle: '仅旧接口',
    code: 'OLD',
    desc: '仅调用旧接口，不触发 Diff 比对',
    dotColor: '#86909C',
    bgColor: '#F2F3F5',
    textColor: '#4E5969',
    phase: 'prepare',
  },
  2: {
    shortTitle: '灰度验证',
    code: 'VALIDATION_GRAY',
    desc: '命中灰度：旧为主 + 新异步 Diff；未命中：仅旧',
    dotColor: '#165DFF',
    bgColor: '#E8F3FF',
    textColor: '#165DFF',
    phase: 'validate',
  },
  3: {
    shortTitle: '全量验证',
    code: 'VALIDATION_ALL',
    desc: '全量流量：旧为主 + 新异步 Diff',
    dotColor: '#0E42D2',
    bgColor: '#DBEAFE',
    textColor: '#0E42D2',
    phase: 'validate',
  },
  4: {
    shortTitle: '灰度切流',
    code: 'GO_LIVE_GRAY',
    desc: '命中灰度：仅调新；未命中：旧为主 + 异步新 Diff',
    dotColor: '#0AA5A2',
    bgColor: '#E6FFFB',
    textColor: '#087F7D',
    phase: 'golive',
  },
  5: {
    shortTitle: '全量切流',
    code: 'GO_LIVE_ALL',
    desc: '全量流量：新为主 + 旧异步 Diff',
    dotColor: '#3451FF',
    bgColor: '#EEF2FF',
    textColor: '#2B44D6',
    phase: 'golive',
  },
  6: {
    shortTitle: '灰度下线',
    code: 'DECOMMISSIONING_GRAY',
    desc: '命中灰度：仅调新；未命中：新为主 + 异步旧 Diff',
    dotColor: '#722ED1',
    bgColor: '#F5E8FF',
    textColor: '#6421C2',
    phase: 'decommission',
  },
  7: {
    shortTitle: '全量下线',
    code: 'DECOMMISSIONING_ALL',
    desc: '仅调用新接口，旧接口安全下线',
    dotColor: '#00B42A',
    bgColor: '#E8FFEA',
    textColor: '#009A29',
    phase: 'decommission',
  },
};

export const antdTheme: ThemeConfig = {
  token: {
    colorPrimary: COLORS.primary,
    colorSuccess: COLORS.success,
    colorWarning: COLORS.warning,
    colorError: COLORS.danger,
    colorInfo: COLORS.primary,
    colorTextBase: COLORS.textPrimary,
    colorTextSecondary: COLORS.textSecondary,
    colorTextTertiary: COLORS.textTertiary,
    colorBorder: COLORS.border,
    colorBorderSecondary: COLORS.borderSubtle,
    colorBgLayout: COLORS.bgCanvas,
    colorBgContainer: COLORS.bgSurface,
    borderRadius: 6,
    borderRadiusLG: 10,
    borderRadiusSM: 4,
    fontSize: 13,
    controlHeight: 34,
    fontFamily:
      "-apple-system, BlinkMacSystemFont, 'Inter', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif",
  },
  components: {
    Button: {
      fontWeight: 500,
      defaultBorderColor: '#D9DCE3',
      primaryShadow: '0 2px 4px rgba(22, 93, 255, 0.18)',
    },
    Card: {
      borderRadiusLG: 10,
      paddingLG: 20,
    },
    Table: {
      headerBg: '#F7F8FA',
      headerColor: '#4E5969',
      headerSplitColor: 'transparent',
      rowHoverBg: '#F7F9FC',
      borderColor: '#EEF0F4',
      cellPaddingBlock: 12,
      cellPaddingInline: 14,
    },
    Modal: {
      borderRadiusLG: 12,
    },
    Drawer: {
      paddingLG: 24,
    },
    Menu: {
      itemBorderRadius: 6,
      itemHeight: 38,
      itemMarginInline: 10,
    },
    Input: {
      activeShadow: '0 0 0 2px rgba(22, 93, 255, 0.12)',
    },
    Select: {
      optionSelectedBg: '#E8F3FF',
      optionSelectedFontWeight: 500,
    },
  },
};
