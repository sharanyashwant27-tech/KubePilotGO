import { createTheme } from '@mui/material/styles'

export const theme = createTheme({
  palette: {
    mode: 'light',
    primary: { main: '#0B3D5C' },
    secondary: { main: '#1F8A70' },
    background: { default: '#F3F6F9', paper: '#FFFFFF' },
  },
  typography: {
    fontFamily: '"IBM Plex Sans", "Segoe UI", sans-serif',
    h4: { fontFamily: '"IBM Plex Sans", sans-serif', fontWeight: 650 },
    h5: { fontFamily: '"IBM Plex Sans", sans-serif', fontWeight: 650 },
    h6: { fontFamily: '"IBM Plex Sans", sans-serif', fontWeight: 600 },
  },
  shape: { borderRadius: 10 },
})
