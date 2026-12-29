import React from 'react';
import { Select, Space } from 'antd';
import { SwapOutlined } from '@ant-design/icons';
import type { MigrationTask } from '../types/migration';
import { TaskStagePill } from './StatusBadge';

interface TaskSelectorBarProps {
  tasks: MigrationTask[];
  selectedKey: string;
  onChange: (key: string) => void;
  totalCount?: number;
  enabledCount?: number;
  extra?: React.ReactNode;
}

export default function TaskSelectorBar({
  tasks,
  selectedKey,
  onChange,
  totalCount,
  enabledCount,
  extra,
}: TaskSelectorBarProps) {
  const currentTask = tasks.find((t) => t.migration_key === selectedKey);

  return (
    <div
      className="mg-card"
      style={{
        padding: '14px 20px',
        marginBottom: 16,
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 14,
      }}
    >
      <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 14 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <span
            style={{
              width: 28,
              height: 28,
              borderRadius: 7,
              background: '#E8F3FF',
              color: '#165DFF',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontSize: 14,
            }}
          >
            <SwapOutlined />
          </span>
          <span style={{ fontSize: 13, fontWeight: 500, color: '#4E5969' }}>当前迁移任务</span>
        </div>

        <Select
          showSearch
          style={{ width: 280 }}
          placeholder="请选择迁移任务"
          value={selectedKey || undefined}
          optionFilterProp="label"
          options={tasks.map((t) => ({
            label: t.migration_key,
            value: t.migration_key,
          }))}
          onChange={onChange}
        />

        {currentTask && <TaskStagePill status={currentTask.status} />}

        {typeof totalCount === 'number' && (
          <Space size={12} style={{ fontSize: 12.5, color: '#86909C', marginLeft: 4 }}>
            <span>
              共 <strong className="mg-num" style={{ color: '#1D2129' }}>{totalCount}</strong> 条规则
            </span>
            {typeof enabledCount === 'number' && (
              <span>
                已启用 <strong className="mg-num" style={{ color: '#00B42A' }}>{enabledCount}</strong> 条
              </span>
            )}
          </Space>
        )}
      </div>

      {extra && <div>{extra}</div>}
    </div>
  );
}
