import React from 'react';
import { Navigate, Route, Routes } from 'react-router-dom';
import { getStoredToken } from './api';
import AppLayout from './components/AppLayout';
import LoginPage from './pages/LoginPage';
import DiffDashboardPage from './pages/DiffDashboardPage';
import MigrationTaskPage from './pages/MigrationTaskPage';
import GrayRulePage from './pages/GrayRulePage';
import DiffRulePage from './pages/DiffRulePage';
import DiffRecordPage from './pages/DiffRecordPage';
import AlertRulePage from './pages/AlertRulePage';
import AlertTemplatePage from './pages/AlertTemplatePage';
import SDKTokenPage from './pages/SDKTokenPage';

function ProtectedShell() {
  if (!getStoredToken()) {
    return <Navigate to="/login" replace />;
  }

  return (
    <AppLayout>
      <Routes>
        <Route path="/" element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DiffDashboardPage />} />
        <Route path="/tasks" element={<MigrationTaskPage />} />
        <Route path="/gray-rules" element={<GrayRulePage />} />
        <Route path="/diff-rules" element={<DiffRulePage />} />
        <Route path="/diff-records" element={<DiffRecordPage />} />
        <Route path="/alert-rules" element={<AlertRulePage />} />
        <Route path="/alert-templates" element={<AlertTemplatePage />} />
        <Route path="/sdk-tokens" element={<SDKTokenPage />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </AppLayout>
  );
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/*" element={<ProtectedShell />} />
    </Routes>
  );
}
