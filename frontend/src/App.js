import React from 'react';
import { HashRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import MainLayout from './layouts/MainLayout';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import ProjectList from './pages/ProjectList';
import ProjectDetail from './pages/ProjectDetail';
import ConfigCenter from './pages/ConfigCenter';
import ConfigItemList from './pages/ConfigItemList';
import ReleaseStrategyList from './pages/ReleaseStrategyList';
import ExperimentList from './pages/ExperimentList';
import ApprovalList from './pages/ApprovalList';
import UserList from './pages/UserList';
import SubUserPermissions from './pages/SubUserPermissions';
import AppList from './pages/AppList';
import DeviceList from './pages/DeviceList';
import AnalyticsPage from './pages/AnalyticsPage';
import AIManagement from './pages/AIManagement';
import AIUsage from './pages/AIUsage';
import EnvironmentList from './pages/EnvironmentList';
import IPGroupList from './pages/IPGroupList';
import PlatformSettings from './pages/PlatformSettings';
import ExperimentMetricsDashboard from './pages/ExperimentMetricsDashboard';
import NotFound from './pages/NotFound';
import { antdTheme } from './theme/tokens';
import { useAuthStore } from './stores/auth';

function PrivateRoute({ children }) {
  const { token } = useAuthStore();
  return token ? children : <Navigate to="/login" />;
}

function App() {
  return (
    <ConfigProvider locale={zhCN} theme={antdTheme}>
      <Router>
        <Routes>
          <Route path="/login" element={<Login />} />
          <Route
            path="/"
            element={
              <PrivateRoute>
                <MainLayout />
              </PrivateRoute>
            }
          >
            <Route index element={<Dashboard />} />
            <Route path="projects" element={<ProjectList />} />
            <Route path="projects/:id" element={<ProjectDetail />} />
            <Route path="projects/:projectId/config-groups" element={<ConfigCenter />} />
            <Route path="config-groups/:groupId/config-items" element={<ConfigItemList />} />
            <Route path="projects/:projectId/release-strategies" element={<ReleaseStrategyList />} />
            <Route path="projects/:projectId/experiments" element={<ExperimentList />} />
            <Route path="projects/:projectId/apps" element={<AppList />} />
            <Route path="devices" element={<DeviceList />} />
            <Route path="analytics" element={<AnalyticsPage />} />
            <Route path="ai-management" element={<AIManagement />} />
            <Route path="ai-usage" element={<AIUsage />} />
            <Route path="environments" element={<EnvironmentList />} />
            <Route path="ip-groups" element={<IPGroupList />} />
            <Route path="platform-settings" element={<PlatformSettings />} />
            <Route path="experiments/:id/metrics" element={<ExperimentMetricsDashboard />} />
            <Route path="approvals" element={<ApprovalList />} />
            <Route path="users" element={<UserList />} />
            <Route path="sub-users" element={<SubUserPermissions />} />
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </Router>
    </ConfigProvider>
  );
}

export default App;