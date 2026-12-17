import React from 'react';
import { AuthProvider, useAuth } from './context/AuthContext';
import Layout from './components/Layout';
import AuthPage from './pages/AuthPage';
import DashboardPage from './pages/DashboardPage';
import AlternatifPage from './pages/AlternatifPage';
import KriteriaPage from './pages/KriteriaPage';
import MatriksPage from './pages/MatriksPage';
import SawCalculationPage from './pages/SawCalculationPage';
import SimulasiPage from './pages/SimulasiPage';
import PerbandinganPage from './pages/PerbandinganPage';
import LaporanPage from './pages/LaporanPage';
import ProfilPage from './pages/ProfilPage';
import { AdminUsersPage, AdminAuditLogPage } from './pages/AdminPage';

function AppRouter() {
  const { user, loading, currentPath } = useAuth();

  if (loading) {
    return (
      <div className="auth-page">
        <div className="auth-card text-center">Memuat aplikasi RateScope...</div>
      </div>
    );
  }

  if (!user) {
    return <AuthPage />;
  }

  const routeMap = {
    '/': { title: 'Dasbor Analitik RateScope', component: <DashboardPage /> },
    '/dashboard': { title: 'Dasbor Analitik RateScope', component: <DashboardPage /> },
    '/simulasi': { title: 'Simulasi Kustomisasi Bobot Investor', component: <SimulasiPage /> },
    '/perbandingan': { title: 'Perbandingan Bank & Kalkulator Bunga', component: <PerbandinganPage /> },
    '/laporan': { title: 'Laporan Resmi & Ekspor Data', component: <LaporanPage /> },
    '/profil': { title: 'Profil & Keamanan Akun', component: <ProfilPage /> },
    '/alternatif': {
      title: 'Master Alternatif Bank',
      roles: ['admin', 'analis'],
      component: <AlternatifPage />,
    },
    '/kriteria': {
      title: 'Master Kriteria & Bobot',
      roles: ['admin', 'analis'],
      component: <KriteriaPage />,
    },
    '/matriks': {
      title: 'Matriks Keputusan (X)',
      roles: ['admin', 'analis'],
      component: <MatriksPage />,
    },
    '/saw': {
      title: 'Perhitungan & Publikasi SAW',
      roles: ['admin', 'analis'],
      component: <SawCalculationPage />,
    },
    '/admin/users': {
      title: 'Manajemen Pengguna',
      roles: ['admin'],
      component: <AdminUsersPage />,
    },
    '/admin/audit-log': {
      title: 'Audit Trail Sistem',
      roles: ['admin'],
      component: <AdminAuditLogPage />,
    },
  };

  const matched = routeMap[currentPath] || routeMap['/dashboard'];
  if (matched.roles && !matched.roles.includes(user.role)) {
    return (
      <Layout>
        <div className="page-header">
          <div>
            <h1 className="page-header-title">Akses Ditolak</h1>
            <p className="page-header-sub">Peran akunmu saat ini tidak memiliki izin untuk membuka halaman ini.</p>
          </div>
        </div>
        <div className="alert alert-error">
          Anda tidak memiliki hak akses ke halaman ini.
        </div>
      </Layout>
    );
  }

  return <Layout>{matched.component}</Layout>;
}

export default function App() {
  return (
    <AuthProvider>
      <AppRouter />
    </AuthProvider>
  );
}
