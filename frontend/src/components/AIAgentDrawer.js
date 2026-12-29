import React, { useEffect, useRef, useState } from 'react';
import {
  Alert,
  Avatar,
  Button,
  Drawer,
  Input,
  Space,
  Spin,
  Typography,
} from 'antd';
import { ClearOutlined, RobotOutlined, SendOutlined, UserOutlined } from '@ant-design/icons';
import { AIMarkdown } from '../components';
import { agentChatStream } from '../api/ai';
import { colors } from '../theme/tokens';

const { TextArea } = Input;
const { Text } = Typography;

const SUGGESTIONS = [
  '这个项目目前有哪些实验？',
  '设备存活率和活跃情况怎么样？',
  '如何接入 Flutter SDK？',
  '帮我梳理配置发布和审批流程',
];

const WELCOME = '你好，我是 YanHuang AI Agent。可以问我 SDK 接入、项目配置、AB 实验、设备埋点和部署运维问题。我会结合当前项目上下文回答。';

export default function AIAgentDrawer({ open, onClose, projectId }) {
  const [messages, setMessages] = useState([{ role: 'assistant', content: WELCOME }]);
  const [input, setInput] = useState('');
  const [streaming, setStreaming] = useState(false);
  const [error, setError] = useState('');
  const abortRef = useRef(null);
  const listRef = useRef(null);

  useEffect(() => {
    if (open && listRef.current) {
      listRef.current.scrollTop = listRef.current.scrollHeight;
    }
  }, [open, messages, streaming]);

  useEffect(() => {
    return () => {
      abortRef.current?.abort();
    };
  }, []);

  const send = async (text) => {
    const content = (text ?? input).trim();
    if (!content || streaming) return;
    const userMessage = { role: 'user', content };
    const nextMessages = [...messages, userMessage];
    setMessages([...nextMessages, { role: 'assistant', content: '' }]);
    setInput('');
    setStreaming(true);
    setError('');
    const controller = new AbortController();
    abortRef.current = controller;
    let received = '';
    try {
      await agentChatStream({
        projectId: projectId || undefined,
        messages: nextMessages.map(({ role, content: c }) => ({ role, content: c })),
        signal: controller.signal,
        onToken: (delta) => {
          received += delta;
          setMessages((current) => {
            const copy = [...current];
            const last = copy[copy.length - 1];
            if (last?.role === 'assistant') last.content = received;
            return copy;
          });
        },
        onDone: (result) => {
          setMessages((current) => {
            const copy = [...current];
            const last = copy[copy.length - 1];
            if (last?.role === 'assistant' && result?.reply) last.content = result.reply;
            return copy;
          });
        },
      });
    } catch (err) {
      if (err?.name !== 'AbortError') {
        const detail = err?.message || 'AI 服务暂不可用';
        setError(detail);
        if (!received) {
          setMessages((current) => {
            const copy = [...current];
            const last = copy[copy.length - 1];
            if (last?.role === 'assistant' && !last.content) {
              last.content = `AI 对话失败：${detail}。你仍然可以使用平台的人工配置、实验和数据页面完成操作。`;
            }
            return copy;
          });
        }
      }
    } finally {
      setStreaming(false);
      abortRef.current = null;
    }
  };

  const stop = () => {
    abortRef.current?.abort();
    setStreaming(false);
  };

  const clear = () => {
    abortRef.current?.abort();
    setStreaming(false);
    setError('');
    setMessages([{ role: 'assistant', content: WELCOME }]);
  };

  return (
    <Drawer
      title={(
        <Space>
          <RobotOutlined style={{ color: colors.brand }} />
          <span>YanHuang AI Agent</span>
        </Space>
      )}
      placement="right"
      width={520}
      open={open}
      onClose={onClose}
      extra={<Button type="text" icon={<ClearOutlined />} onClick={clear}>清空</Button>}
      styles={{ body: { padding: 0, display: 'flex', flexDirection: 'column', height: '100%' } }}
    >
      <div style={{ padding: '10px 16px', borderBottom: '1px solid #E4E7EC', background: '#F8FAFC' }}>
        <Text type="secondary">
          {projectId ? `已绑定当前项目上下文 · ${projectId}` : '未绑定项目，将回答平台通用问题'}
        </Text>
      </div>
      <div ref={listRef} style={{ flex: 1, overflowY: 'auto', padding: 16, background: '#F5F7FA' }}>
        <Space direction="vertical" size={14} style={{ width: '100%' }}>
          {messages.map((msg, index) => (
            <div
              key={`${msg.role}-${index}`}
              style={{
                display: 'flex',
                justifyContent: msg.role === 'user' ? 'flex-end' : 'flex-start',
                gap: 8,
              }}
            >
              {msg.role === 'assistant' && (
                <Avatar size={28} style={{ backgroundColor: colors.brand, flexShrink: 0 }} icon={<RobotOutlined />} />
              )}
              <div
                style={{
                  maxWidth: '82%',
                  background: msg.role === 'user' ? colors.brand : '#FFFFFF',
                  color: msg.role === 'user' ? '#FFFFFF' : '#1F2933',
                  borderRadius: 12,
                  padding: '10px 12px',
                  boxShadow: '0 1px 2px rgba(16,24,40,.06)',
                  border: msg.role === 'user' ? 'none' : '1px solid #E4E7EC',
                  whiteSpace: msg.role === 'user' ? 'pre-wrap' : 'normal',
                  wordBreak: 'break-word',
                }}
              >
                {msg.role === 'assistant'
                  ? <AIMarkdown content={msg.content || (streaming ? '正在思考…' : '')} />
                  : msg.content}
                {msg.role === 'assistant' && streaming && index === messages.length - 1 && (
                  <Spin size="small" style={{ marginLeft: 6 }} />
                )}
              </div>
              {msg.role === 'user' && (
                <Avatar size={28} style={{ backgroundColor: '#667085', flexShrink: 0 }} icon={<UserOutlined />} />
              )}
            </div>
          ))}
          {error && <Alert type="warning" showIcon message="AI 暂不可用" description={error} />}
        </Space>
      </div>
      <div style={{ padding: 12, borderTop: '1px solid #E4E7EC', background: '#FFFFFF' }}>
        <Space wrap size={6} style={{ marginBottom: 8 }}>
          {SUGGESTIONS.map((item) => (
            <Button key={item} size="small" onClick={() => send(item)} disabled={streaming}>{item}</Button>
          ))}
        </Space>
        <Space align="end" style={{ width: '100%' }}>
          <TextArea
            autoSize={{ minRows: 1, maxRows: 5 }}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="输入问题，Enter 发送，Shift+Enter 换行"
            onPressEnter={(e) => {
              if (!e.shiftKey) {
                e.preventDefault();
                send();
              }
            }}
            disabled={streaming}
          />
          {streaming ? (
            <Button danger onClick={stop}>停止</Button>
          ) : (
            <Button type="primary" icon={<SendOutlined />} onClick={() => send()} disabled={!input.trim()}>发送</Button>
          )}
        </Space>
      </div>
    </Drawer>
  );
}
