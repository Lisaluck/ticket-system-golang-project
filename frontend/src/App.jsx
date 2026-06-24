import { useState, useEffect } from 'react'
import { api } from './api'
import AuthPage from './components/AuthPage'
import Dashboard from './components/Dashboard'

export default function App() {
  const [token, setToken] = useState(api.getToken())
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    setToken(api.getToken())
    setLoading(false)
  }, [])

  const handleAuth = (newToken) => {
    api.setToken(newToken)
    setToken(newToken)
  }

  const handleLogout = () => {
    api.clearToken()
    setToken(null)
  }

  if (loading) {
    return (
      <div className="app-loading">
        <div className="spinner" />
      </div>
    )
  }

  return (
    <div className="app">
      {token ? (
        <Dashboard onLogout={handleLogout} />
      ) : (
        <AuthPage onAuth={handleAuth} />
      )}
    </div>
  )
}
