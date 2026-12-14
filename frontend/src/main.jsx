import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import CompanyRouter from './components/layout/CompanyRouter'
import './assets/styles/fonts.css'
import './assets/styles/global.css'
import './assets/styles/liquid-glass.css'

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    {/* BrowserRouter với basename = '/<mã công ty>' (đường dẫn theo công ty, services/companyPath.js) */}
    <CompanyRouter>
      <App />
    </CompanyRouter>
  </React.StrictMode>
)
