import React from 'react';
import { Typography } from 'antd';
import { spacing } from '../theme/tokens';

const { Title, Text } = Typography;

export default function PageShell({ title, description, actions, children, tabs }) {
  return (
    <section aria-label={typeof title === 'string' ? title : '页面'}>
      <div style={{
        display: 'flex',
        alignItems: 'flex-start',
        justifyContent: 'space-between',
        gap: spacing.md,
        marginBottom: tabs ? spacing.md : spacing.lg,
        flexWrap: 'wrap',
      }}>
        <div>
          <Title level={4} style={{ margin: 0 }}>{title}</Title>
          {description && <Text type="secondary">{description}</Text>}
        </div>
        {actions && <div style={{ display: 'flex', gap: spacing.sm, flexWrap: 'wrap' }}>{actions}</div>}
      </div>
      {tabs}
      {children}
    </section>
  );
}
