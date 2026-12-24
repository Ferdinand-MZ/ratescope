import React, { useState } from 'react';
import { useAuth } from '../context/AuthContext';
import RateScopeLogo from '../components/RateScopeLogo';
import { AssistantAvatar } from '../components/AssistantIllustration';

export default function AuthPage() {
  const { login, register, currentPath, navigate } = useAuth();
  const [mode, setMode] = useState(currentPath === '/register' ? 'register' : 'login');
  const [namaLengkap, setNamaLengkap] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const switchMode = (m) => {
    setMode(m);
    setError('');
    setSuccess('');
    navigate(m === 'register' ? '/register' : '/login');
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (submitting) return;
    setError('');
    setSuccess('');
    setSubmitting(true);
    try {
      if (mode === 'login') {
        await login(email, password);
      } else {
        await register(namaLengkap, email, password);
        setSuccess('Registrasi akun investor berhasil! Silakan masuk ke RateScope.');
        setMode('login');
        navigate('/login');
      }
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  };

  const fillDemo = (demoEmail, demoPass) => {
    setMode('login');
    setEmail(demoEmail);
    setPassword(demoPass);
    setError('');
  };

  return (
    <div className="auth-page">
      <div className="auth-shell">
        <div className="auth-welcome-panel">
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <RateScopeLogo size={42} />
            <div>
              <h1 style={{ margin: 0, fontSize: '1.45rem', fontWeight: 800, letterSpacing: '-0.02em', color: 'var(--text)' }}>
                RateScope
              </h1>
              <span style={{ fontSize: '0.82rem', color: 'var(--text-muted)' }}>
                Analisis &amp; Pemilihan Deposito Bank
              </span>
            </div>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: 16, marginTop: 6 }}>
            <AssistantAvatar size={92} />
            <div className="asst-bubble">
              <strong className="asst-bubble-title">Halo, selamat datang di RateScope!</strong>
              <p className="asst-bubble-text">
                {mode === 'login'
                  ? 'Masuk untuk membandingkan suku bunga deposito, menguji simulasi bobot pribadimu, dan melihat skor SAW terbaru.'
                  : 'Buat akun investor gratis untuk menyimpan skenario simulasi deposito dan mengekspor laporan pribadimu.'}
              </p>
            </div>
          </div>

          <div style={{ fontSize: '0.82rem', color: 'var(--text-muted)', lineHeight: 1.55 }}>
            Perhitungan dilakukan secara presisi menggunakan metode <strong>Simple Additive Weighting (SAW)</strong> dan dilengkapi proyeksi bunga bersih setelah PPh Final 20%.
          </div>
        </div>

        <div className="auth-card">
          <div className="auth-tabs">
            <button
              type="button"
              className={`auth-tab ${mode === 'login' ? 'active' : ''}`}
              onClick={() => switchMode('login')}
            >
              Masuk
            </button>
            <button
              type="button"
              className={`auth-tab ${mode === 'register' ? 'active' : ''}`}
              onClick={() => switchMode('register')}
            >
              Daftar Investor
            </button>
          </div>

          {error && <div className="alert alert-error">{error}</div>}
          {success && <div className="alert alert-success">{success}</div>}

          <form onSubmit={handleSubmit}>
            {mode === 'register' && (
              <div className="form-group">
                <label className="form-label">Nama Lengkap</label>
                <input
                  type="text"
                  className="form-control"
                  value={namaLengkap}
                  onChange={(e) => setNamaLengkap(e.target.value)}
                  required
                  minLength={3}
                  maxLength={150}
                  placeholder="Nama lengkap investor"
                />
              </div>
            )}

            <div className="form-group">
              <label className="form-label">Email</label>
              <input
                type="email"
                className="form-control"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                maxLength={255}
                placeholder="nama@domain.id"
              />
            </div>

            <div className="form-group">
              <label className="form-label">Kata Sandi</label>
              <input
                type="password"
                className="form-control"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                minLength={8}
                maxLength={128}
                placeholder="Minimal 8 karakter"
              />
            </div>

            <button
              type="submit"
              className="btn btn-primary"
              style={{ width: '100%', marginTop: 8, padding: '12px 18px' }}
              disabled={submitting}
            >
              {submitting
                ? 'Memproses...'
                : mode === 'login'
                ? 'Masuk ke RateScope'
                : 'Daftar Akun Investor'}
            </button>
          </form>

          <div className="demo-box">
            <strong>Akun Bawaan (Klik untuk isi cepat):</strong>
            <div className="btn-group" style={{ marginTop: 8 }}>
              <button
                type="button"
                className="btn btn-outline btn-sm"
                onClick={() => fillDemo('admin@spk-deposito.id', 'Admin123!')}
              >
                Admin
              </button>
              <button
                type="button"
                className="btn btn-outline btn-sm"
                onClick={() => fillDemo('analis@spk-deposito.id', 'Analis123!')}
              >
                Analis
              </button>
              <button
                type="button"
                className="btn btn-outline btn-sm"
                onClick={() => fillDemo('investor@spk-deposito.id', 'Investor123!')}
              >
                Investor
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
