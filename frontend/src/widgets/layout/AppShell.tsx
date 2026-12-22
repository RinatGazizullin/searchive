import { Box } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import { Outlet, useMatch } from 'react-router'
import Sidebar from './Sidebar'
import Topbar from './Topbar'
import NodeInspector from './NodeInspector'
import { useUiStore } from '@/app/store/ui'
import { getSurfaceTokens } from '@/app/theme'
import { useRealtimeSync } from '@/shared/api/ws'

export default function AppShell() {
  useRealtimeSync()
  const theme = useTheme()
  const palette = useUiStore((st) => st.palette)
  const s = getSurfaceTokens(theme.palette.mode, palette)
  const inspectorOpen = useUiStore((st) => st.inspectorOpen)
  const isProjectFilesRoute = Boolean(useMatch('/projects/:projectId'))
  const isFileRoute = Boolean(useMatch('/files/:fileId'))
  const isSearchRoute = Boolean(useMatch('/search'))
  const isSettingsRoute = Boolean(useMatch('/profile'))
  const fullBleed = isProjectFilesRoute || isFileRoute || isSettingsRoute
  const supportsInspector = isProjectFilesRoute || isSearchRoute

  return (
    <Box
      sx={{
        display: 'flex',
        flexDirection: 'column',
        height: '100vh',
        overflow: 'hidden',
        bgcolor: s.surfaceDim,
      }}
    >
      <Topbar />
      <Box
        sx={{
          flex: 1,
          display: 'flex',
          minHeight: 0,
          px: 2,
          pb: 2,
        }}
      >
        <Sidebar />
        <Box
          component="main"
          sx={{
            flex: 1,
            minWidth: 0,
            minHeight: 0,
            ml: { xs: 0, md: 2 },
            bgcolor: 'background.paper',
            borderRadius: '20px',
            border: '1px solid',
            borderColor: 'divider',
            display: 'flex',
            flexDirection: 'column',
            overflow: fullBleed ? 'hidden' : 'auto',
            p: fullBleed ? 0 : { xs: 2, md: 3 },
          }}
        >
          <Outlet />
        </Box>
        {supportsInspector && <NodeInspector open={inspectorOpen} />}
      </Box>
    </Box>
  )
}
