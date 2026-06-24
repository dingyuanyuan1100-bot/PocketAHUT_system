import React from 'react'
import ReactDOM from 'react-dom/client'
import { Toaster } from 'react-hot-toast'

import App from './App'
import './index.css'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <Toaster
      position="top-center"
      toastOptions={{
        style: {
          background: '#fff',
          color: '#212529',
          border: '1px solid #e9ecef',
          borderRadius: '12px',
          boxShadow: '0 4px 12px rgba(0,0,0,0.08)',
        },
      }}
    />
    <App />
  </React.StrictMode>,
)
