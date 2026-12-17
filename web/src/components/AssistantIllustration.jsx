import React from 'react';

/**
 * Editorial flat-geometric SVG illustration of RateScope's friendly financial advisor.
 * Pure CSS animations (blink, gentle wave, floating bubble) respect prefers-reduced-motion.
 */
export function AssistantAvatar({ size = 84 }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 120 120"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
      className="asst-svg"
    >
      {/* Soft warm backdrop */}
      <circle cx="60" cy="60" r="54" fill="#FFF0F3" />
      <circle cx="60" cy="60" r="46" fill="#FFFFFF" stroke="#EBEBEB" strokeWidth="1.5" />

      {/* Minimalist chart motif in background */}
      <rect x="82" y="34" width="4" height="10" rx="2" fill="#DDDDDD" />
      <rect x="89" y="29" width="4" height="15" rx="2" fill="#008A05" fillOpacity="0.45" />

      {/* Hair back */}
      <path
        d="M36 55C36 37 46 27 60 27C74 27 84 37 84 55V72C84 75 81 77 78 77H42C39 77 36 75 36 72V55Z"
        fill="#222222"
      />

      {/* Torso / Coral blazer */}
      <path
        d="M30 104C32 87 44 79 60 79C76 79 88 87 90 104H30Z"
        fill="#FF385C"
      />
      {/* Crisp white collar V-neck */}
      <path d="M51 79L60 93L69 79H51Z" fill="#FFFFFF" />

      {/* Neck & Head */}
      <rect x="54" y="68" width="12" height="14" rx="5" fill="#F2C6B6" />
      <ellipse cx="60" cy="54" rx="17" ry="19" fill="#F7D3C5" />

      {/* Editorial bangs */}
      <path
        d="M43 49C45 36 54 32 63 32C71 32 77 39 77 48C70 43 58 41 43 49Z"
        fill="#222222"
      />

      {/* Eyes with subtle CSS blink */}
      <g className="asst-eyes">
        <circle cx="53.5" cy="54" r="2.1" fill="#222222" />
        <circle cx="66.5" cy="54" r="2.1" fill="#222222" />
      </g>

      {/* Warm smile & subtle blush */}
      <circle cx="48.5" cy="58.5" r="2.6" fill="#FF385C" fillOpacity="0.18" />
      <circle cx="71.5" cy="58.5" r="2.6" fill="#FF385C" fillOpacity="0.18" />
      <path
        d="M55 61.5C56.8 64 63.2 64 65 61.5"
        stroke="#222222"
        strokeWidth="2"
        strokeLinecap="round"
      />

      {/* Gentle waving hand */}
      <g className="asst-hand">
        <rect x="85" y="72" width="10" height="15" rx="5" fill="#F7D3C5" />
        <path
          d="M84 85L88 97H96L93 84"
          fill="#FF385C"
        />
      </g>
    </svg>
  );
}

export default function AssistantTipCard({ title, message, size = 68, actionLabel, onAction }) {
  return (
    <div className="assistant-card stagger-item">
      <div className="assistant-avatar-slot">
        <AssistantAvatar size={size} />
      </div>
      <div className="assistant-content">
        <div className="asst-bubble">
          {title && <strong className="asst-bubble-title">{title}</strong>}
          <p className="asst-bubble-text">{message}</p>
        </div>
        {actionLabel && onAction && (
          <button type="button" className="btn btn-outline btn-sm" onClick={onAction} style={{ marginTop: 10 }}>
            {actionLabel}
          </button>
        )}
      </div>
    </div>
  );
}
