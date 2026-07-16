import { lazy, Suspense } from 'react'
import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuthStore } from '@/store/auth-store'
import DashboardLayout from '@/components/layout/DashboardLayout'
import AuthLayout from '@/components/layout/AuthLayout'
import { Skeleton } from '@/components/ui/skeleton'

const LoginPage = lazy(() => import('@/pages/auth/LoginPage'))
const ForgotPasswordPage = lazy(() => import('@/pages/auth/ForgotPasswordPage'))
const ResetPasswordPage = lazy(() => import('@/pages/auth/ResetPasswordPage'))
const TwoFactorPage = lazy(() => import('@/pages/auth/TwoFactorPage'))

const DashboardPage = lazy(() => import('@/pages/dashboard/DashboardPage'))
const AccountsPage = lazy(() => import('@/pages/accounts/AccountsPage'))
const AccountDetailPage = lazy(() => import('@/pages/accounts/AccountDetailPage'))
const AccountFormPage = lazy(() => import('@/pages/accounts/AccountFormPage'))
const UsersPage = lazy(() => import('@/pages/users/UsersPage'))
const UserFormPage = lazy(() => import('@/pages/users/UserFormPage'))
const SMSComposePage = lazy(() => import('@/pages/sms/SMSComposePage'))
const SMSBulkPage = lazy(() => import('@/pages/sms/SMSBulkPage'))
const SMSHistoryPage = lazy(() => import('@/pages/sms/SMSHistoryPage'))
const SMSDetailPage = lazy(() => import('@/pages/sms/SMSDetailPage'))
const ContactsPage = lazy(() => import('@/pages/phonebook/ContactsPage'))
const ContactFormPage = lazy(() => import('@/pages/phonebook/ContactFormPage'))
const GroupsPage = lazy(() => import('@/pages/phonebook/GroupsPage'))
const TemplatesPage = lazy(() => import('@/pages/templates/TemplatesPage'))
const SenderIDsPage = lazy(() => import('@/pages/senderids/SenderIDsPage'))
const ProvidersPage = lazy(() => import('@/pages/providers/ProvidersPage'))
const ReportsPage = lazy(() => import('@/pages/reports/ReportsPage'))
const APIKeysPage = lazy(() => import('@/pages/apikeys/APIKeysPage'))
const SettingsPage = lazy(() => import('@/pages/settings/SettingsPage'))
const NotificationsPage = lazy(() => import('@/pages/notifications/NotificationsPage'))

function PageLoader() {
  return (
    <div className="p-6 space-y-4">
      <Skeleton className="h-8 w-64" />
      <Skeleton className="h-4 w-96" />
      <div className="mt-8 space-y-3">
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-12 w-full" />
      </div>
    </div>
  )
}

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated)
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

export default function AppRouter() {
  return (
    <Suspense fallback={<PageLoader />}>
      <Routes>
        <Route element={<AuthLayout />}>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/forgot-password" element={<ForgotPasswordPage />} />
          <Route path="/reset-password" element={<ResetPasswordPage />} />
          <Route path="/two-factor" element={<TwoFactorPage />} />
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
          <Route path="/accounts/bayiler" element={<AccountsPage />} />
          <Route path="/accounts/musteriler" element={<AccountsPage />} />
          <Route path="/accounts" element={<AccountsPage />} />
          <Route path="/accounts/new" element={<AccountFormPage />} />
          <Route path="/accounts/:id" element={<AccountDetailPage />} />
          <Route path="/accounts/:id/edit" element={<AccountFormPage />} />
          <Route path="/users" element={<UsersPage />} />
          <Route path="/users/new" element={<UserFormPage />} />
          <Route path="/users/:id/edit" element={<UserFormPage />} />
          <Route path="/sms/send" element={<SMSComposePage />} />
          <Route path="/sms/compose" element={<SMSComposePage />} />
          <Route path="/sms/bulk" element={<SMSBulkPage />} />
          <Route path="/sms/history" element={<SMSHistoryPage />} />
          <Route path="/sms/:id" element={<SMSDetailPage />} />
          <Route path="/phonebook/contacts" element={<ContactsPage />} />
          <Route path="/phonebook/contacts/new" element={<ContactFormPage />} />
          <Route path="/phonebook/contacts/:id/edit" element={<ContactFormPage />} />
          <Route path="/phonebook/groups" element={<GroupsPage />} />
          <Route path="/templates" element={<TemplatesPage />} />
          <Route path="/sender-ids" element={<SenderIDsPage />} />
          <Route path="/providers" element={<ProvidersPage />} />
          <Route path="/sms-routes" element={<ProvidersPage />} />
          <Route path="/pricing" element={<ReportsPage />} />
          <Route path="/wallet" element={<ReportsPage />} />
          <Route path="/wallet/transfers" element={<ReportsPage />} />
          <Route path="/reports" element={<ReportsPage />} />
          <Route path="/api-keys" element={<APIKeysPage />} />
          <Route path="/settings" element={<SettingsPage />} />
          <Route path="/notifications" element={<NotificationsPage />} />
        </Route>

        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </Suspense>
  )
}
