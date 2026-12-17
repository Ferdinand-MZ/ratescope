import React from 'react';

export default function RateScopeLogo({ size = 34 }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 36 36"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      {/* Rounded geometric scope frame */}
      <rect
        x="3"
        y="3"
        width="30"
        height="30"
        rx="9"
        stroke="#FF385C"
        strokeWidth="2.2"
      />
      {/* Scope crosshair ticks */}
      <path
        d="M18 3V6.5M18 29.5V33M3 18H6.5M29.5 18H33"
        stroke="#FF385C"
        strokeWidth="2"
        strokeLinecap="round"
      />
      {/* Ascending minimalist rate bars */}
      <rect x="10.5" y="19" width="3.5" height="7" rx="1.75" fill="#222222" />
      <rect x="16.25" y="14.5" width="3.5" height="11.5" rx="1.75" fill="#222222" />
      <rect x="22" y="10" width="3.5" height="16" rx="1.75" fill="#FF385C" />
    </svg>
  );
}
