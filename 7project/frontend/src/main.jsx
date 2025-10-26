import React from 'react'
import ReactDOM from 'react-dom/client'
import Index from './index.jsx'  
import './style.css'              
import { HashRouter } from 'react-router-dom'
ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <HashRouter>
      <Index />
    </HashRouter>
  </React.StrictMode>
)
