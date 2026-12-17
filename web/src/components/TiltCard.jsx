import React, { useState, useEffect } from 'react';

function isTiltDisabled() {
  if (typeof window === 'undefined') return true;
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const coarse = window.matchMedia('(pointer: coarse)').matches;
  const narrow = window.innerWidth <= 768;
  return reduced || coarse || narrow;
}

export default function TiltCard({ className = '', style = {}, children, maxTilt = 4.5 }) {
  const [transform, setTransform] = useState('');
  const [disabled, setDisabled] = useState(isTiltDisabled);

  useEffect(() => {
    const onResize = () => setDisabled(isTiltDisabled());
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  const handleMouseMove = (e) => {
    if (disabled) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const px = (e.clientX - rect.left) / rect.width;
    const py = (e.clientY - rect.top) / rect.height;
    const rotY = (px - 0.5) * maxTilt * 2;
    const rotX = (0.5 - py) * maxTilt * 2;
    setTransform(`rotateX(${rotX.toFixed(2)}deg) rotateY(${rotY.toFixed(2)}deg) translateY(-2px)`);
  };

  const handleMouseLeave = () => {
    if (transform) setTransform('');
  };

  return (
    <div className="tilt-wrap">
      <div
        className={`tilt-card ${className}`}
        style={{ ...style, transform: disabled ? undefined : transform }}
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMouseLeave}
      >
        {children}
      </div>
    </div>
  );
}
