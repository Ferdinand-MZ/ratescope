import React, { useState } from 'react';
import { useAuth } from '../context/AuthContext';
import RateScopeLogo from './RateScopeLogo';

const MENU_ITEMS = [
  { path: '/dashboard', label: 'Dasbor Analitik', roles: ['admin', 'analis', 'investor'], section: 'Utama' },
  { path: '/simulasi', label: 'Simulasi Bobot Investor', roles: ['admin', 'analis', 'investor'], section: 'Utama' },
  { path: '/perbandingan', label: 'Perbandingan & Kalkulator', roles: ['admin', 'analis', 'investor'], section: 'Utama' },
  { path: '/laporan', label: 'Laporan & Ekspor', roles: ['admin', 'analis', 'investor'], section: 'Utama' },

  { path: '/alternatif', label: 'Master Alternatif Bank', roles: ['admin', 'analis'], section: 'Manajemen SAW' },
  { path: '/kriteria', label: 'Master Kriteria & Bobot', roles: ['admin', 'analis'], section: 'Manajemen SAW' },
  { path: '/matriks', label: 'Matriks Keputusan (X)', roles: ['admin', 'analis'], section: 'Manajemen SAW' },
  { path: '/saw', label: 'Perhitungan & Publikasi SAW', roles: ['admin', 'analis'], section: 'Manajemen SAW' },

  { path: '/admin/users', label: 'Manajemen Pengguna', roles: ['admin'], section: 'Administrasi' },
  { path: '/admin/audit-log', label: 'Audit Trail (Append-Only)', roles: ['admin'], section: 'Administrasi' },
];

function getInitials(name) {
  const parts = String(name || 'RS').trim().split(/\s+/);
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

export default function Layout({ children }) {
  const { user, currentPath, navigate, logout } = useAuth();
  const [drawerOpen, setDrawerOpen] = useState(false);

  const visibleItems = MENU_ITEMS.filter((m) => m.roles.includes(user?.role));
  const sections = [...new Set(visibleItems.map((m) => m.section))];

  const handleNav = (path) => {
    navigate(path);
    setDrawerOpen(false);
  };

  return (
    <div className="app-shell">
      <div
        className={`sidebar-overlay ${drawerOpen ? 'open' : ''}`}
        onClick={() => setDrawerOpen(false)}
      />

      <aside className={`sidebar ${drawerOpen ? 'open' : ''}`}>
        <div className="sidebar-brand">
          <RateScopeLogo size={36} />
          <div>
            <h1 className="brand-wordmark">RateScope</h1>
            <span className="brand-sub">Deposito Bank SAW</span>
          </div>
        </div>

        <nav className="sidebar-nav" aria-label="Navigasi utama">
          {sections.map((sec) => (
            <div key={sec}>
              <div className="nav-section-label">{sec}</div>
              {visibleItems
                .filter((m) => m.section === sec)
                .map((m) => {
                  const isActive =
                    currentPath === m.path || (currentPath === '/' && m.path === '/dashboard');
                  return (
                    <button
                      key={m.path}
                      className={`nav-link ${isActive ? 'active' : ''}`}
                      onClick={() => handleNav(m.path)}
                    >
                      {m.label}
                    </button>
                  );
                })}
            </div>
          ))}
        </nav>

        <div className="sidebar-footer">
          <button
            type="button"
            className={`sidebar-profile-btn ${currentPath === '/profil' ? 'active' : ''}`}
            onClick={() => handleNav('/profil')}
            title="Buka pengaturan profil dan kata sandi"
          >
            <div className="user-avatar" aria-hidden="true">
              {getInitials(user?.nama_lengkap)}
            </div>
            <div className="sidebar-user-meta">
              <div className="sidebar-user-name">{user?.nama_lengkap}</div>
              <span className="sidebar-user-role">
                {user?.role} · Kelola Profil
              </span>
            </div>
          </button>

          <button
            type="button"
            className="btn btn-outline btn-sm"
            style={{ width: '100%' }}
            onClick={logout}
          >
            Keluar
          </button>
        </div>
      </aside>

      <div className="main-area">
        <header className="mobile-bar">
          <button
            type="button"
            className="menu-toggle"
            onClick={() => setDrawerOpen((v) => !v)}
            aria-label="Buka menu navigasi"
          >
            &#9776;
          </button>
          <div className="mobile-brand">
            <RateScopeLogo size={24} />
            <span>RateScope</span>
          </div>
        </header>

        <main key={currentPath} className="content-container animate-page">
          {children}
        </main>
      </div>
    </div>
  );
}
