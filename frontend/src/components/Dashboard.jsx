import { useState, useEffect, useCallback } from 'react'
import { api } from '../api'
import TicketCard from './TicketCard'
import CreateTicketForm from './CreateTicketForm'

export default function Dashboard({ onLogout }) {
  const [tickets, setTickets] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [showCreate, setShowCreate] = useState(false)

  const loadTickets = useCallback(async () => {
    setError('')
    try {
      const data = await api.getTickets()
      setTickets(data)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadTickets()
  }, [loadTickets])

  const handleCreated = () => {
    setShowCreate(false)
    setLoading(true)
    loadTickets()
  }

  const handleStatusUpdate = async (id, status) => {
    try {
      await api.updateStatus(id, status)
      loadTickets()
    } catch (err) {
      setError(err.message)
    }
  }

  const counts = {
    open: tickets.filter((t) => t.status === 'open').length,
    in_progress: tickets.filter((t) => t.status === 'in_progress').length,
    closed: tickets.filter((t) => t.status === 'closed').length,
  }

  return (
    <div className="dashboard">
      <header className="topbar">
        <div className="logo">
          <span className="logo-icon">◈</span>
          <span>Ticket System</span>
        </div>
        <button type="button" className="btn ghost" onClick={onLogout}>
          Logout
        </button>
      </header>

      <main className="dashboard-main">
        <div className="dashboard-header">
          <div>
            <h1>My Tickets</h1>
            <p className="muted">View and manage your support tickets</p>
          </div>
          <button type="button" className="btn primary" onClick={() => setShowCreate(true)}>
            + New Ticket
          </button>
        </div>

        <div className="stats-row">
          <div className="stat-card open">
            <span className="stat-label">Open</span>
            <span className="stat-value">{counts.open}</span>
          </div>
          <div className="stat-card progress">
            <span className="stat-label">In Progress</span>
            <span className="stat-value">{counts.in_progress}</span>
          </div>
          <div className="stat-card closed">
            <span className="stat-label">Closed</span>
            <span className="stat-value">{counts.closed}</span>
          </div>
        </div>

        {error && <div className="alert error">{error}</div>}

        {loading ? (
          <div className="loading-state">
            <div className="spinner" />
            <span>Loading tickets...</span>
          </div>
        ) : tickets.length === 0 ? (
          <div className="empty-state">
            <p>No tickets yet</p>
            <button type="button" className="btn primary" onClick={() => setShowCreate(true)}>
              Create your first ticket
            </button>
          </div>
        ) : (
          <div className="ticket-grid">
            {tickets.map((ticket) => (
              <TicketCard
                key={ticket.id}
                ticket={ticket}
                onStatusUpdate={handleStatusUpdate}
              />
            ))}
          </div>
        )}
      </main>

      {showCreate && (
        <CreateTicketForm
          onClose={() => setShowCreate(false)}
          onCreated={handleCreated}
        />
      )}
    </div>
  )
}
