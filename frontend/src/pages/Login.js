import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Form, Input, Button, Card, message, Modal } from 'antd';
import { UserOutlined, LockOutlined } from '@ant-design/icons';
import { authApi, userApi } from '../api/api';
import { useAuthStore } from '../stores/auth';
import { getErrorMessage } from '../utils/labels';

const PASSWORD_PATTERN = /^(?=.*[A-Za-z])(?=.*\d).{8,}$/;

function Login() {
  const [loading, setLoading] = useState(false);
  const [changePasswordVisible, setChangePasswordVisible] = useState(false);
  const [changePasswordUserId, setChangePasswordUserId] = useState(null);
  const [currentPassword, setCurrentPassword] = useState('');
  const [challengeVisible, setChallengeVisible] = useState(false);
  const [challenge, setChallenge] = useState('');
  const [challengeUserId, setChallengeUserId] = useState(null);
  const [challengeCode, setChallengeCode] = useState('');
  const [pendingPassword, setPendingPassword] = useState('');
  const [changePasswordForm] = Form.useForm();

  const completeLogin = async (data, username) => {
    setToken(data.token);
    setUser({ id: data.user_id, username });
    try {
      const meRes = await authApi.getCurrentUser();
      if (meRes?.data) {
        setUser(meRes.data);
      }
    } catch (meError) {
      // 保留登录接口返回的基础用户信息
    }
    if (data.force_change_password) {
      setCurrentPassword(pendingPassword);
      setChangePasswordUserId(data.user_id);
      setChangePasswordVisible(true);
      message.warning('首次登录，请修改默认密码');
    } else {
      message.success('登录成功');
      navigate('/');
    }
  };

  const handleVerifyChallenge = async () => {
    setLoading(true);
    try {
      const res = await authApi.verifyTwoFactor({ challenge_id: challenge, code: challengeCode });
      setChallengeVisible(false);
      setChallenge('');
      setChallengeCode('');
      await completeLogin(res.data, challengeUserId || '用户');
    } catch (error) {
      message.error(getErrorMessage(error, '两步验证码校验失败'));
    } finally {
      setLoading(false);
    }
  };
  const navigate = useNavigate();
  const { setToken, setUser } = useAuthStore();

  const handleLogin = async (values) => {
    setLoading(true);
    try {
      const res = await authApi.login({
        username: values.username,
        password: values.password,
      });

      if (res.data.requires_two_factor) {
        setChallenge(res.data.challenge_id);
        setChallengeUserId(res.data.user_id);
        setPendingPassword(values.password);
        setChallengeVisible(true);
        message.info('请输入两步验证码');
        return;
      }

      setPendingPassword(values.password);
      await completeLogin(res.data, values.username);
    } catch (error) {
      message.error(getErrorMessage(error, '登录失败'));
    } finally {
      setLoading(false);
    }
  };

  const handleChangePassword = async (values) => {
    if (values.new_password !== values.confirm_password) {
      message.error('两次输入的密码不一致');
      return;
    }

    setLoading(true);
    try {
      await userApi.changePassword(changePasswordUserId, {
        old_password: currentPassword || pendingPassword,
        new_password: values.new_password,
      });
      message.success('密码修改成功，请重新登录');
      setChangePasswordVisible(false);
      useAuthStore.getState().logout();
      navigate('/login');
    } catch (error) {
      message.error(getErrorMessage(error, '密码修改失败'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div
      style={{
        height: '100vh',
        display: 'flex',
        justifyContent: 'center',
        alignItems: 'center',
        background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
      }}
    >
      <Card
        style={{
          width: 400,
          borderRadius: 8,
          boxShadow: '0 4px 12px rgba(0, 0, 0, 0.15)',
        }}
      >
        <div style={{ textAlign: 'center', marginBottom: 24 }}>
          <h1 style={{ fontSize: 28, marginBottom: 8 }}>炎黄</h1>
          <p style={{ color: '#666' }}>开源云配置管理平台</p>
        </div>
        <Form onFinish={handleLogin} size="large">
          <Form.Item
            name="username"
            rules={[{ required: true, message: '请输入用户名' }]}
          >
            <Input prefix={<UserOutlined />} placeholder="用户名" />
          </Form.Item>
          <Form.Item
            name="password"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password prefix={<LockOutlined />} placeholder="密码" />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={loading} block>
              登录
            </Button>
          </Form.Item>
        </Form>
      </Card>

      {/* 强制改密码弹窗 */}
      <Modal
        title="修改默认密码"
        open={changePasswordVisible}
        onCancel={() => {
          setChangePasswordVisible(false);
          useAuthStore.getState().logout();
        }}
        footer={null}
        closable={false}
      >
        <p style={{ marginBottom: 16, color: '#faad14' }}>
          检测到您使用的是默认密码，为了安全，请立即修改密码。
        </p>
        <Form form={changePasswordForm} onFinish={handleChangePassword} layout="vertical">
          <Form.Item
            name="new_password"
            label="新密码"
            rules={[
              { required: true, message: '请输入新密码' },
              {
                pattern: PASSWORD_PATTERN,
                message: '密码至少8位，且必须包含字母和数字',
              },
            ]}
          >
            <Input.Password prefix={<LockOutlined />} placeholder="请输入新密码" />
          </Form.Item>
          <Form.Item
            name="confirm_password"
            label="确认新密码"
            rules={[
              { required: true, message: '请确认新密码' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('new_password') === value) {
                    return Promise.resolve();
                  }
                  return Promise.reject(new Error('两次输入的密码不一致'));
                },
              }),
            ]}
          >
            <Input.Password prefix={<LockOutlined />} placeholder="请确认新密码" />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={loading} block>
              修改密码
            </Button>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="两步验证"
        open={challengeVisible}
        confirmLoading={loading}
        onOk={handleVerifyChallenge}
        onCancel={() => setChallengeVisible(false)}
      >
        <Input
          size="large"
          placeholder="6 位动态验证码"
          value={challengeCode}
          onChange={(event) => setChallengeCode(event.target.value)}
          maxLength={6}
        />
      </Modal>
    </div>
  );
}

export default Login;
