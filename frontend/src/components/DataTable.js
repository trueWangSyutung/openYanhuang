import React from 'react';
import { Table } from 'antd';
import { spacing } from '../theme/tokens';

export default function DataTable({ columns, data, rowKey = 'id', size = 'middle', pagination, scroll, ...rest }) {
  const responsivePagination = pagination === false ? false : {
    pageSize: 10,
    showSizeChanger: true,
    showTotal: (total) => `共 ${total} 条`,
    ...(pagination || {}),
  };

  return (
    <Table
      rowKey={rowKey}
      size={size}
      columns={columns}
      dataSource={data}
      pagination={responsivePagination}
      scroll={{ x: scroll || 'max-content' }}
      style={{ marginTop: spacing.sm }}
      {...rest}
    />
  );
}
