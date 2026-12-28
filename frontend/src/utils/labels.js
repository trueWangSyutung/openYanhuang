export const ENV_LABELS = {
  dev: '开发环境',
  staging: '预发布环境',
  production: '生产环境',
  default: '默认环境',
};

export const ENV_COLORS = {
  dev: 'blue',
  staging: 'orange',
  production: 'red',
  default: 'default',
};

export const VALUE_TYPE_LABELS = {
  number: '数值型',
  string: '字符串型',
  boolean: '布尔型',
};

export const CONFIG_ITEM_STATUS_LABELS = {
  draft: '草稿',
  pending_review: '待审批',
  published: '已发布',
  archived: '已归档',
};

export const CONFIG_ITEM_STATUS_COLORS = {
  draft: 'default',
  pending_review: 'orange',
  published: 'green',
  archived: 'red',
};

export const CHANGE_TYPE_LABELS = {
  create: '创建',
  update: '更新',
  rollback: '回滚',
  ab_switch: 'AB切换',
};

export const APPROVAL_TYPE_LABELS = {
  config_publish: '配置发布',
  config_rollback: '配置回滚',
  experiment_start: '实验启动',
  experiment_stop: '实验停止',
  strategy_change: '策略变更',
};

export const APPROVAL_STATUS_LABELS = {
  pending: '待审批',
  approved: '已通过',
  rejected: '已驳回',
  completed: '已完成',
  cancelled: '已取消',
};

export const APPROVAL_STATUS_COLORS = {
  pending: 'orange',
  approved: 'green',
  rejected: 'red',
  completed: 'blue',
  cancelled: 'default',
};

export const PRIORITY_LABELS = {
  low: '低',
  normal: '普通',
  high: '高',
  critical: '紧急',
};

export const PRIORITY_COLORS = {
  low: 'default',
  normal: 'blue',
  high: 'orange',
  critical: 'red',
};

export const EXPERIMENT_STATUS_LABELS = {
  draft: '草稿',
  pending_review: '待审批',
  ready: '就绪',
  running: '运行中',
  paused: '已暂停',
  concluded: '已结束',
  terminated: '已终止',
};

export const EXPERIMENT_STATUS_COLORS = {
  draft: 'default',
  pending_review: 'orange',
  ready: 'blue',
  running: 'green',
  paused: 'gold',
  concluded: 'purple',
  terminated: 'red',
};

export const APP_STATUS_LABELS = {
  active: '启用',
  disabled: '禁用',
};

export const DEVICE_STATUS_LABELS = {
  registered: '已注册',
  disabled: '已禁用',
};

export const DEVICE_STATUS_COLORS = {
  registered: 'green',
  disabled: 'red',
};

export const USER_STATUS_LABELS = {
  active: '启用',
  disabled: '禁用',
};

export function getErrorMessage(error, fallback) {
  return error?.response?.data?.error || error?.message || fallback;
}
