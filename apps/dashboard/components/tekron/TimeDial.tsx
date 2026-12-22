const TICKS = Array.from({ length: 60 }, (_, i) => i);

/** Portal dial from the Tekron site, used to count down the days to one event. */
export function TimeDial({ days, label }: { days: number; label: string }) {
  return (
    <div className="tk-dial">
      <svg viewBox="0 0 400 400" fill="none" stroke="#fff" aria-hidden="true">
        <defs>
          <radialGradient id="tk-portal">
            <stop offset="0.35" stopColor="#cbd5e1" stopOpacity="0" />
            <stop offset="0.8" stopColor="#cbd5e1" stopOpacity="0.16" />
            <stop offset="1" stopColor="#cbd5e1" stopOpacity="0" />
          </radialGradient>
        </defs>
        <circle cx="200" cy="200" r="196" fill="url(#tk-portal)" stroke="none" />
        <g className="tk-dial-ring">
          {TICKS.map((i) => (
            <line
              key={i}
              x1="200"
              x2="200"
              y1="8"
              y2={i % 5 === 0 ? 28 : 16}
              strokeWidth={i % 5 === 0 ? 2.5 : 1}
              strokeOpacity={i % 5 === 0 ? 0.95 : 0.5}
              transform={`rotate(${i * 6} 200 200)`}
            />
          ))}
        </g>
        <g className="tk-dial-ring tk-dial-ring-back">
          <circle cx="200" cy="200" r="158" strokeOpacity=".75" strokeWidth="7" strokeDasharray="150 40 60 80" />
          <circle cx="200" cy="200" r="142" strokeOpacity=".3" strokeWidth="2" strokeDasharray="4 9" />
        </g>
        <circle cx="200" cy="200" r="126" strokeOpacity=".4" />
      </svg>
      <div className="tk-dial-face">
        <span className="tk-dial-number">{days}</span>
        <span className="tk-dial-label">{label}</span>
      </div>
    </div>
  );
}
