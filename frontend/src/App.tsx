import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuthStore } from '@/store/auth-store'
import AuthLayout from '@/components/layout/AuthLayout'
import DashboardLayout from '@/components/layout/DashboardLayout'
import LoginPage from '@/pages/auth/LoginPage'
import ForgotPasswordPage from '@/pages/auth/ForgotPasswordPage'
import ResetPasswordPage from '@/pages/auth/ResetPasswordPage'
import DashboardPage from '@/pages/dashboard/DashboardPage'
import BayiListPage from '@/pages/accounts/BayiListPage'
import MusteriListPage from '@/pages/accounts/MusteriListPage'
import AccountDetailPage from '@/pages/accounts/AccountDetailPage'
import UsersPage from '@/pages/users/UsersPage'
import SMSSendPage from '@/pages/sms/SMSSendPage'
import SMSBulkPage from '@/pages/sms/SMSBulkPage'
import SMSHistoryPage from '@/pages/sms/SMSHistoryPage'
import ContactsPage from '@/pages/phonebook/ContactsPage'
import GroupsPage from '@/pages/phonebook/GroupsPage'
import TemplatesPage from '@/pages/templates/TemplatesPage'
import SenderIDsPage from '@/pages/senderids/SenderIDsPage'
import WalletPage from '@/pages/wallet/WalletPage'
import TransfersPage from '@/pages/wallet/TransfersPage'
import ReportsPage from '@/pages/reports/ReportsPage'
import APIKeysPage from '@/pages/apikeys/APIKeysPage'
import SettingsPage from '@/pages/settings/SettingsPage'
import ProfilePage from '@/pages/profile/ProfilePage'
import DocumentsPage from '@/pages/documents/DocumentsPage'

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated)
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

export default function App() {
  return (
    <Routes>
      <Route element={<AuthLayout />}>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/forgot-password" element={<ForgotPasswordPage />} />
        <Route path="/reset-password" element={<ResetPasswordPage />} />
      </Route>

      <Route
        element={
          <ProtectedRoute>
            <DashboardLayout />
          </ProtectedRoute>
        }
      >
        <Route path="/" element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/accounts/bayiler" element={<BayiListPage />} />
        <Route path="/accounts/musteriler" element={<MusteriListPage />} />
        <Route path="/accounts/:id" element={<AccountDetailPage />} />
        <Route path="/users" element={<UsersPage />} />
        <Route path="/sms/send" element={<SMSSendPage />} />
        <Route path="/sms/bulk" element={<SMSBulkPage />} />
        <Route path="/sms/history" element={<SMSHistoryPage />} />
        <Route path="/phonebook/contacts" element={<ContactsPage />} />
        <Route path="/phonebook/groups" element={<GroupsPage />} />
        <Route path="/templates" element={<TemplatesPage />} />
        <Route path="/sender-ids" element={<SenderIDsPage />} />
        <Route path="/wallet" element={<WalletPage />} />
        <Route path="/wallet/transfers" element={<TransfersPage />} />
        <Route path="/documents" element={<DocumentsPage />} />
        <Route path="/reports" element={<ReportsPage />} />
        <Route path="/api-keys" element={<APIKeysPage />} />
        <Route path="/settings" element={<SettingsPage />} />
        <Route path="/profile" element={<ProfilePage />} />
      </Route>

      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  )
}
