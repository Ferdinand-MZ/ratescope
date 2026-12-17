import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import { roundHalfUp3 } from '../services/api';

export function PreferenceBarChart({ items = [] }) {
  const canvasRef = useRef(null);
  const chartRef = useRef(null);

  useEffect(() => {
    if (!canvasRef.current || items.length === 0) return;
    const ctx = canvasRef.current.getContext('2d');

    const labels = items.map((d) => `${d.kode_alternatif}: ${d.nama_bank}`);
    const values = items.map((d) => Number(roundHalfUp3(d.nilai_preferensi)));
    const colors = values.map((v, idx) => {
      if (idx === 0 && v >= 0.85) return '#008A05';
      if (v >= 0.85) return '#008A05';
      if (v >= 0.7) return '#FF385C';
      if (v >= 0.55) return '#C26700';
      return '#C13515';
    });

    if (chartRef.current) {
      chartRef.current.data.labels = labels;
      chartRef.current.data.datasets[0].data = values;
      chartRef.current.data.datasets[0].backgroundColor = colors;
      chartRef.current.update('active');
      return;
    }

    chartRef.current = new Chart(ctx, {
      type: 'bar',
      data: {
        labels,
        datasets: [
          {
            label: 'Nilai Preferensi (Vi)',
            data: values,
            backgroundColor: colors,
            borderRadius: 10,
            borderSkipped: false,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        animation: {
          duration: 480,
          easing: 'easeOutQuart',
        },
        plugins: {
          legend: { display: false },
          tooltip: {
            backgroundColor: '#222222',
            padding: 10,
            cornerRadius: 8,
            callbacks: {
              label: (c) => `Skor Vi: ${Number(c.raw).toFixed(3)}`,
            },
          },
        },
        scales: {
          x: {
            grid: { display: false },
            ticks: { color: '#222222', font: { weight: '600' } },
          },
          y: {
            beginAtZero: true,
            max: 1.05,
            grid: { color: '#EBEBEB' },
            ticks: { color: '#717171', callback: (v) => Number(v).toFixed(2) },
          },
        },
      },
    });
  }, [items]);

  useEffect(() => {
    return () => {
      if (chartRef.current) {
        chartRef.current.destroy();
        chartRef.current = null;
      }
    };
  }, []);

  return (
    <div className="chart-box">
      <canvas ref={canvasRef} />
    </div>
  );
}

const PALETTE = ['#FF385C', '#008A05', '#222222', '#C26700', '#717171'];

export function NormalizedRadarChart({ items = [] }) {
  const canvasRef = useRef(null);
  const chartRef = useRef(null);

  useEffect(() => {
    if (!canvasRef.current || items.length === 0 || !items[0]?.rincian?.length) return;
    const ctx = canvasRef.current.getContext('2d');

    const labels = items[0].rincian.map((r) => `${r.kode_kriteria} (${r.nama_kriteria})`);
    const datasets = items.slice(0, 5).map((alt, idx) => ({
      label: `${alt.kode_alternatif} ${alt.nama_bank}`,
      data: alt.rincian.map((r) => Number(roundHalfUp3(r.rij))),
      borderColor: PALETTE[idx % PALETTE.length],
      backgroundColor: PALETTE[idx % PALETTE.length] + '1F',
      borderWidth: 2,
      pointRadius: 3.5,
      pointBackgroundColor: PALETTE[idx % PALETTE.length],
    }));

    if (chartRef.current) {
      chartRef.current.destroy();
      chartRef.current = null;
    }

    chartRef.current = new Chart(ctx, {
      type: labels.length >= 3 ? 'radar' : 'bar',
      data: { labels, datasets },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        animation: { duration: 480, easing: 'easeOutQuart' },
        plugins: {
          legend: {
            position: 'bottom',
            labels: { usePointStyle: true, boxWidth: 8, color: '#222222' },
          },
        },
        scales:
          labels.length >= 3
            ? {
                r: {
                  min: 0,
                  max: 1,
                  ticks: { stepSize: 0.25, backdropColor: 'transparent', color: '#717171' },
                  grid: { color: '#EBEBEB' },
                  angleLines: { color: '#EBEBEB' },
                  pointLabels: { color: '#222222', font: { weight: '600', size: 11 } },
                },
              }
            : {
                y: { min: 0, max: 1, grid: { color: '#EBEBEB' } },
              },
      },
    });

    return () => {
      if (chartRef.current) {
        chartRef.current.destroy();
        chartRef.current = null;
      }
    };
  }, [items]);

  return (
    <div className="chart-box">
      <canvas ref={canvasRef} />
    </div>
  );
}
