function getNextStatus(status) {
  if (status === 'open') return 'in_progress'
  if (status === 'in_progress') return 'closed'
  return null
}

function formatStatus(status) {
  return status.replace('_', ' ')
}

function formatDate(dateStr) {
  return new Date(dateStr).toLocaleString('en-IN', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export default function TicketCard({ ticket, onStatusUpdate }) {
  const nextStatus = getNextStatus(ticket.status)

  return (
    <article className={`ticket-card status-${ticket.status}`}>
      <div className="ticket-card-header">
        <span className={`badge ${ticket.status}`}>{formatStatus(ticket.status)}</span>
        <span className="ticket-id">#{ticket.id}</span>
      </div>

      <h3 className="ticket-title">{ticket.title}</h3>
      <p className="ticket-desc">{ticket.description || 'No description'}</p>

      <div className="ticket-meta">
        <span>Created {formatDate(ticket.created_at)}</span>
        <span>Updated {formatDate(ticket.updated_at)}</span>
      </div>

      {nextStatus && (
        <button
          type="button"
          className="btn secondary small"
          onClick={() => onStatusUpdate(ticket.id, nextStatus)}
        >
          Move to {formatStatus(nextStatus)}
        </button>
      )}
    </article>
  )
}
