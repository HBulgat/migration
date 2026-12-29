import React from 'react';

interface PageHeaderProps {
  title: string;
  subtitle?: string;
  badge?: React.ReactNode;
  extra?: React.ReactNode;
}

export default function PageHeader({ title, subtitle, badge, extra }: PageHeaderProps) {
  return (
    <div
      style={{
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'flex-end',
        justifyContent: 'space-between',
        gap: 16,
        marginBottom: 20,
      }}
    >
      <div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <h1
            style={{
              margin: 0,
              fontSize: 20,
              fontWeight: 600,
              color: '#1D2129',
              lineHeight: 1.35,
              letterSpacing: '-0.015em',
            }}
          >
            {title}
          </h1>
          {badge}
        </div>
        {subtitle && (
          <div style={{ marginTop: 4, fontSize: 13, color: '#86909C', lineHeight: 1.5 }}>
            {subtitle}
          </div>
        )}
      </div>
      {extra && <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>{extra}</div>}
    </div>
  );
}
