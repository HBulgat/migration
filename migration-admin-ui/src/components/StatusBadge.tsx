import React from 'react';
import { Tooltip } from 'antd';
import { COLORS, STAGE_STYLE } from '../theme';
import type { AlertChannel, DiffRuleType, GrayRuleType, MigrationTaskStatus } from '../types/migration';

export function TaskStagePill({
  status,
  showCode = false,
  withTooltip = true,
}: {
  status: MigrationTaskStatus;
  showCode?: boolean;
  withTooltip?: boolean;
}) {
  const s = STAGE_STYLE[status] ?? STAGE_STYLE[1];
  const node = (
    <span
      className="mg-pill"
      style={{ backgroundColor: s.bgColor, color: s.textColor }}
    >
      <span className="mg-pill-dot" style={{ backgroundColor: s.dotColor }} />
      <span>
        L{status} · {s.shortTitle}
      </span>
      {showCode && (
        <span style={{ opacity: 0.72, fontSize: 11, fontFamily: 'var(--mg-font-mono)' }}>
          {s.code}
        </span>
      )}
    </span>
  );
  return withTooltip ? <Tooltip title={`${s.code}：${s.desc}`}>{node}</Tooltip> : node;
}

export function DiffStatusPill({ hasDiff }: { hasDiff: boolean }) {
  return hasDiff ? (
    <span className="mg-pill" style={{ backgroundColor: COLORS.dangerSoft, color: COLORS.danger }}>
      <span className="mg-pill-dot" style={{ backgroundColor: COLORS.danger }} />
      有差异
    </span>
  ) : (
    <span className="mg-pill" style={{ backgroundColor: COLORS.successSoft, color: COLORS.success }}>
      <span className="mg-pill-dot" style={{ backgroundColor: COLORS.success }} />
      完全一致
    </span>
  );
}

const GRAY_TYPE_STYLE: Record<GrayRuleType, { label: string; bg: string; color: string; dot: string }> = {
  PERCENTAGE: { label: '百分比', bg: '#E8F3FF', color: '#165DFF', dot: '#165DFF' },
  WHITELIST: { label: '白名单', bg: '#E8FFEA', color: '#009A29', dot: '#00B42A' },
  BLACKLIST: { label: '黑名单', bg: '#FFECE8', color: '#D92D20', dot: '#F53F3F' },
  EXPRESSION: { label: '表达式', bg: '#F5E8FF', color: '#6421C2', dot: '#722ED1' },
};

export function GrayRuleTypePill({ type }: { type: GrayRuleType }) {
  const meta = GRAY_TYPE_STYLE[type] ?? { label: type, bg: '#F2F3F5', color: '#4E5969', dot: '#86909C' };
  return (
    <span className="mg-pill" style={{ backgroundColor: meta.bg, color: meta.color }}>
      <span className="mg-pill-dot" style={{ backgroundColor: meta.dot }} />
      <span>{meta.label}</span>
      <span style={{ opacity: 0.72, fontSize: 11, fontFamily: 'var(--mg-font-mono)' }}>{type}</span>
    </span>
  );
}

const DIFF_TYPE_STYLE: Record<DiffRuleType, { label: string; bg: string; color: string; dot: string }> = {
  IGNORE: { label: '忽略字段', bg: '#F2F3F5', color: '#4E5969', dot: '#86909C' },
  TOLERANCE: { label: '数值容差', bg: '#FFF7E8', color: '#D25F00', dot: '#FF7D00' },
  SCRIPT: { label: 'CEL 脚本', bg: '#F5E8FF', color: '#6421C2', dot: '#722ED1' },
  SORT: { label: '数组排序', bg: '#E8F3FF', color: '#165DFF', dot: '#165DFF' },
};

export function DiffRuleTypePill({ type }: { type: DiffRuleType }) {
  const meta = DIFF_TYPE_STYLE[type] ?? { label: type, bg: '#F2F3F5', color: '#4E5969', dot: '#86909C' };
  return (
    <span className="mg-pill" style={{ backgroundColor: meta.bg, color: meta.color }}>
      <span className="mg-pill-dot" style={{ backgroundColor: meta.dot }} />
      <span>{meta.label}</span>
      <span style={{ opacity: 0.72, fontSize: 11, fontFamily: 'var(--mg-font-mono)' }}>{type}</span>
    </span>
  );
}

export function DiffOpPill({ op }: { op: string }) {
  const map: Record<string, { bg: string; color: string }> = {
    ADD: { bg: COLORS.successSoft, color: COLORS.success },
    REMOVE: { bg: COLORS.dangerSoft, color: COLORS.danger },
    MODIFY: { bg: COLORS.warningSoft, color: COLORS.warning },
  };
  const s = map[op] ?? { bg: '#F2F3F5', color: '#4E5969' };
  return (
    <span
      className="mg-pill mg-mono"
      style={{ backgroundColor: s.bg, color: s.color, fontSize: 11.5, padding: '1px 8px' }}
    >
      {op || 'DIFF'}
    </span>
  );
}

export function ChannelPill({ channel }: { channel: AlertChannel | string }) {
  const isFeishu = channel === 'FEISHU';
  return (
    <span
      className="mg-pill"
      style={{
        backgroundColor: isFeishu ? '#E8F3FF' : '#FFF7E8',
        color: isFeishu ? '#165DFF' : '#D25F00',
      }}
    >
      <span
        className="mg-pill-dot"
        style={{ backgroundColor: isFeishu ? '#165DFF' : '#FF7D00' }}
      />
      {isFeishu ? '飞书 Webhook' : channel}
    </span>
  );
}
