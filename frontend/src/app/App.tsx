import { Suspense, lazy, useEffect } from 'react'
import { Navigate, Route, Routes, useLocation } from 'react-router'
import { Box } from '@mui/material'
import { useAuthStore } from '@/app/store/auth'
import { onUnauthorized } from '@/shared/api/client'
import AppShell from '@/widgets/layout/AppShell'
import AuthLayout from '@/widgets/auth/AuthLayout'
import LoginPage from '@/pages/auth/LoginPage'
import RegisterPage from '@/pages/auth/RegisterPage'
import { M3MorphLoader } from '@/shared/ui/expressive'

const ProjectsPage = lazy(() => import('@/pages/projects/ProjectsPage'))
const ProjectPage = lazy(() => import('@/pages/projects/ProjectPage'))
const ProjectSettingsPage = lazy(() => import('@/pages/projects/ProjectSettingsPage'))
const FilePage = lazy(() => import('@/pages/file/FilePage'))
const SearchPage = lazy(() => import('@/pages/search/SearchPage'))
const InboxPage = lazy(() => import('@/pages/inbox/InboxPage'))
const ModerationPage = lazy(() => import('@/pages/moderation/ModerationPage'))
const AdminUsersPage = lazy(() => import('@/pages/admin/AdminUsersPage'))
const AdminJobsPage = lazy(() => import('@/pages/admin/AdminJobsPage'))
const AdminActivityPage = lazy(() => import('@/pages/admin/AdminActivityPage'))
const AdminAuditPage = lazy(() => import('@/pages/admin/AdminAuditPage'))
const ProfilePage = lazy(() => import('@/pages/profile/ProfilePage'))
const NotFoundPage = lazy(() => import('@/pages/NotFoundPage'))

function FullscreenLoader() {
  return (
    <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: '100vh' }}>
      <M3MorphLoader size={28} contained />
    </Box>
  )
}

export default function App() {
  const status = useAuthStore((s) => s.status)
  const userId = useAuthStore((s) => s.user?.id)
  const bootstrap = useAuthStore((s) => s.bootstrap)
  const logout = useAuthStore((s) => s.logout)
  const location = useLocation()

  useEffect(() => {
    void bootstrap()
  }, [bootstrap])

  useEffect(() => onUnauthorized(() => void logout()), [logout])

  if (status === 'idle' || status === 'loading') return <FullscreenLoader />

  const isAuthenticated = status === 'authenticated'

  return (
    <Suspense fallback={<FullscreenLoader />}>
      <Routes>
        <Route element={isAuthenticated ? <Navigate to="/" replace /> : <AuthLayout />}>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />
        </Route>
        <Route
          element={
            isAuthenticated ? (
              <AppShell key={userId ?? 'anon'} />
            ) : (
              <Navigate to="/login" state={{ from: location.pathname + location.search }} replace />
            )
          }
        >
          <Route index element={<ProjectsPage />} />
          <Route path="projects/:projectId" element={<ProjectPage />} />
          <Route path="projects/:projectId/settings" element={<ProjectSettingsPage />} />
          <Route path="files/:fileId" element={<FilePage />} />
          <Route path="search" element={<SearchPage />} />
          <Route path="inbox" element={<InboxPage />} />
          <Route path="moderation" element={<ModerationPage />} />
          <Route path="admin/users" element={<AdminUsersPage />} />
          <Route path="admin/jobs" element={<AdminJobsPage />} />
          <Route path="admin/activity" element={<AdminActivityPage />} />
          <Route path="admin/audit" element={<AdminAuditPage />} />
          <Route path="profile" element={<ProfilePage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </Suspense>
  )
}
