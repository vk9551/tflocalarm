import { useRef, useLayoutEffect, useState, useCallback } from 'react'
import { resources, connections } from './data/topology'
import './App.css'

const LAYER = { 'logic-app': 0, 'function-app': 1, 'key-vault': 1, 'aws-account': 2 }
const LAYER_LABELS = ['Logic Apps', 'Functions & Key Vault', 'AWS Accounts (External)']

const TYPE_CFG = {
  'logic-app':    { color: '#6366F1', bg: '#EEF2FF', border: '#A5B4FC', label: 'Logic App' },
  'function-app': { color: '#D97706', bg: '#FFFBEB', border: '#FCD34D', label: 'Function App' },
  'key-vault':    { color: '#059669', bg: '#ECFDF5', border: '#6EE7B7', label: 'Key Vault'   },
  'aws-account':  { color: '#475569', bg: '#F8FAFC', border: '#94A3B8', label: 'AWS Account' },
}

const CONN_CFG = {
  'function-call': { color: '#6366F1', label: 'Function Call' },
  'key-vault':     { color: '#059669', label: 'Key Vault'     },
  'sqs':           { color: '#D97706', label: 'SQS'           },
  's3':            { color: '#2563EB', label: 'S3'            },
}

function readableName(label) {
  const parts = label.split('-')
  const markers = new Set(['la', 'fa', 'kv', 'aws'])
  const start = parts.findIndex(p => markers.has(p))
  if (start === -1) return label
  const regions = new Set(['eastus', 'westus', 'eastus2', 'westeurope', 'northeurope', 'centralus'])
  const end = regions.has(parts[parts.length - 1]) ? parts.length - 1 : parts.length
  return parts.slice(start + 1, end).map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') || label
}

function Card({ resource, selected, dimmed, onSelect, refCb }) {
  const cfg = TYPE_CFG[resource.type] || TYPE_CFG['aws-account']
  return (
    <div
      ref={refCb}
      className={`card${selected ? ' card--on' : ''}${dimmed ? ' card--dim' : ''}`}
      style={{ '--c': cfg.color, '--bg': cfg.bg, '--bd': cfg.border }}
      onClick={onSelect}
    >
      <div className="card__badge">{cfg.label}</div>
      <div className="card__name">{readableName(resource.label)}</div>
      <div className="card__plan">{resource.plan}</div>
      <div className="card__count">{resource.itemLabel}: <b>{resource.items.length}</b></div>
    </div>
  )
}

function Detail({ resource, conns, allResources, onClose, onNav }) {
  const cfg = TYPE_CFG[resource.type] || TYPE_CFG['aws-account']
  return (
    <aside className="detail">
      <button className="detail__close" onClick={onClose}>✕</button>
      <div className="detail__top" style={{ borderColor: cfg.color }}>
        <span className="detail__badge" style={{ background: cfg.color }}>{cfg.label}</span>
        <h2>{readableName(resource.label)}</h2>
        <code>{resource.label}</code>
        <p>{resource.plan} · {resource.region}</p>
      </div>

      <div className="detail__section">
        <h3>{resource.itemLabel} <em>({resource.items.length})</em></h3>
        <ul>{resource.items.map(i => <li key={i}>{i}</li>)}</ul>
      </div>

      <div className="detail__section">
        <h3>Connections <em>({conns.length})</em></h3>
        {conns.map((c, i) => {
          const ccfg = CONN_CFG[c.type] || { color: '#999', label: c.type }
          const out = c.from === resource.id
          const otherId = out ? c.to : c.from
          const other = allResources.find(r => r.id === otherId)
          return (
            <div key={i} className="conn" onClick={() => onNav(otherId)}>
              <span className="conn__badge" style={{ background: ccfg.color }}>{ccfg.label}</span>
              <span className="conn__arrow">{out ? '→' : '←'}</span>
              <div className="conn__right">
                <span className="conn__peer">{other ? readableName(other.label) : otherId}</span>
                <span className="conn__desc">{c.label}</span>
              </div>
            </div>
          )
        })}
      </div>
    </aside>
  )
}

export default function App() {
  const [selected, setSelected] = useState(null)
  const cardRefs = useRef({})
  const canvasRef = useRef(null)
  const svgRef = useRef(null)
  const [lines, setLines] = useState([])

  const layers = [0, 1, 2].map(i => resources.filter(r => LAYER[r.type] === i))

  const recalc = useCallback(() => {
    const canvas = canvasRef.current
    const svg = svgRef.current
    if (!canvas || !svg) return
    const cr = canvas.getBoundingClientRect()
    svg.setAttribute('width', cr.width)
    svg.setAttribute('height', cr.height)

    setLines(connections.map((c, i) => {
      const fe = cardRefs.current[c.from]
      const te = cardRefs.current[c.to]
      if (!fe || !te) return null
      const fr = fe.getBoundingClientRect()
      const tr = te.getBoundingClientRect()
      const x1 = fr.left + fr.width / 2 - cr.left
      const y1 = fr.bottom - cr.top
      const x2 = tr.left + tr.width / 2 - cr.left
      const y2 = tr.top - cr.top
      const mid = (y1 + y2) / 2
      return { ...c, i, x1, y1, x2, y2, path: `M${x1},${y1} C${x1},${mid} ${x2},${mid} ${x2},${y2}` }
    }).filter(Boolean))
  }, [])

  useLayoutEffect(() => {
    recalc()
    window.addEventListener('resize', recalc)
    return () => window.removeEventListener('resize', recalc)
  }, [recalc])

  const selRes   = selected ? resources.find(r => r.id === selected) : null
  const selConns = selected ? connections.filter(c => c.from === selected || c.to === selected) : []
  const hlSet    = new Set(selConns.flatMap(c => [c.from, c.to]))

  return (
    <div className="app">
      <header className="header">
        <div className="header__left">
          <h1>EIP Architecture Topology</h1>
          <p>eip-local · {resources.length} resources · {connections.length} connections · click any card to inspect</p>
        </div>
        <div className="legend">
          {Object.entries(CONN_CFG).map(([type, cfg]) => (
            <span key={type} className="legend__item">
              <span className="legend__dot" style={{ background: cfg.color }} />
              {cfg.label}
            </span>
          ))}
        </div>
      </header>

      <div className={`main${selRes ? ' main--split' : ''}`}>
        <div className="canvas" ref={canvasRef}>
          <svg ref={svgRef} className="svg-lines">
            <defs>
              {Object.entries(CONN_CFG).map(([type, cfg]) => (
                <marker key={type} id={`a-${type}`} markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto">
                  <path d="M0,0 L0,7 L7,3.5 z" fill={cfg.color} />
                </marker>
              ))}
            </defs>
            {lines.map((ln, i) => {
              const cfg = CONN_CFG[ln.type] || { color: '#aaa' }
              const active = !selected || ln.from === selected || ln.to === selected
              return (
                <path key={i} d={ln.path} fill="none"
                  stroke={cfg.color} strokeWidth={active ? 2 : 1}
                  strokeOpacity={active ? 0.65 : 0.07}
                  markerEnd={`url(#a-${ln.type})`}
                />
              )
            })}
          </svg>

          {layers.map((layer, li) => (
            <div key={li} className="layer">
              <div className="layer__label">{LAYER_LABELS[li]}</div>
              <div className="layer__row">
                {layer.map(r => (
                  <Card
                    key={r.id}
                    resource={r}
                    selected={selected === r.id}
                    dimmed={!!selected && !hlSet.has(r.id)}
                    onSelect={() => setSelected(selected === r.id ? null : r.id)}
                    refCb={el => { cardRefs.current[r.id] = el }}
                  />
                ))}
              </div>
            </div>
          ))}
        </div>

        {selRes && (
          <Detail
            resource={selRes}
            conns={selConns}
            allResources={resources}
            onClose={() => setSelected(null)}
            onNav={id => setSelected(id)}
          />
        )}
      </div>
    </div>
  )
}
