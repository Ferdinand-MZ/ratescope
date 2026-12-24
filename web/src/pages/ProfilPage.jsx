import React, { useEffect, useState } from 'react';
import { apiRequest } from '../services/api';
import { useAuth } from '../context/AuthContext';
import TiltCard from '../components/TiltCard';
import CountUpNumber from '../components/CountUpNumber';
import AssistantTipCard from '../components/AssistantIllustration';

export default function ProfilPage() {
  const { user, simulasiCount, refreshMe } = useAuth();
  const [namaLengkap, setNamaLengkap] = useState(user?.nama_lengkap || '');
  const [savingProfile, setSavingProfile] = useState(false);
  const [profileMsg, setProfileMsg] = useState('');
  const [profileErr, setProfileErr] = useState('');

  const [passwordLama, setPasswordLama] = useState('');
  const [passwordBaru, setPasswordBaru] = useState('');
  const [konfirmasiPassword, setKonfirmasiPassword] = useState('');
  const [savingPassword, setSavingPassword] = useState(false);
  const [passMsg, setPassMsg] = useState('');
  const [passErr, setPassErr] = useState('');

  useEffect(() => {
    refreshMe();
  }, [refreshMe]);

  useEffect(() => {
    if (user?.nama_lengkap) {
      setNamaLengkap(user.nama_lengkap);
    }
  }, [user?.nama_lengkap]);

  const handleProfileSave = async (e) => {
    e.preventDefault();
    if (savingProfile) return;
    setProfileErr('');
    setProfileMsg('');

    const trimmed = namaLengkap.trim();
    if (trimmed.length < 3) {
      setProfileErr('Nama lengkap minimal terdiri dari 3 karakter.');
      return;
    }

    setSavingProfile(true);
    try {
      const res = await apiRequest('/api/v1/profil', {
        method: 'PUT',
        body: JSON.stringify({ nama_lengkap: trimmed }),
      });
      await refreshMe();
      setProfileMsg(res.message || 'Nama profil kamu berhasil diperbarui.');
    } catch (err) {
      setProfileErr(err.message);
    } finally {
      setSavingProfile(false);
    }
  };

  const handlePasswordSave = async (e) => {
    e.preventDefault();
    if (savingPassword) return;
    setPassErr('');
    setPassMsg('');

    if (passwordBaru.length < 8 || !/[A-Za-z]/.test(passwordBaru) || !/\d/.test(passwordBaru)) {
      setPassErr('Kata sandi baru minimal 8 karakter dan wajib kombinasi huruf serta angka.');
      return;
    }
    if (passwordBaru !== konfirmasiPassword) {
      setPassErr('Konfirmasi kata sandi baru belum cocok. Coba periksa lagi.');
      return;
    }

    setSavingPassword(true);
    try {
      const res = await apiRequest('/api/v1/profil/password', {
        method: 'PUT',
        body: JSON.stringify({
          password_lama: passwordLama,
          password_baru: passwordBaru,
          konfirmasi_password: konfirmasiPassword,
        }),
      });
      setPasswordLama('');
      setPasswordBaru('');
      setKonfirmasiPassword('');
      setPassMsg(res.message || 'Kata sandi kamu berhasil diperbarui.');
    } catch (err) {
      setPassErr(err.message);
    } finally {
      setSavingPassword(false);
    }
  };

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Profil &amp; Keamanan Akun</h1>
          <p className="page-header-sub">
            Perbarui identitas tampilanmu, ganti kata sandi secara mandiri, dan pantau ringkasan aktivitas akun.
          </p>
        </div>
        <div className="page-header-actions">
          <span className="badge badge-emerald" style={{ textTransform: 'uppercase' }}>
            Peran: {user?.role}
          </span>
        </div>
      </div>

      <AssistantTipCard
        title="Ruang Kelola Akun Pribadi"
        message="Perubahan nama lengkap langsung tersinkronisasi ke panel navigasi tanpa perlu muat ulang halaman. Untuk menjaga keamanan, peran dan status aktif akun hanya dikelola oleh Administrator."
        size={64}
      />

      <div className="kpi-grid">
        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">Peran Akun</div>
          <div className="kpi-value" style={{ textTransform: 'capitalize', fontSize: '1.35rem' }}>
            {user?.role}
          </div>
          <div className="kpi-sub">Status akun: {user?.is_active ? 'Aktif' : 'Nonaktif'}</div>
        </TiltCard>

        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">Bergabung Sejak</div>
          <div className="kpi-value" style={{ fontSize: '1.1rem' }}>
            {user?.created_at ? new Date(user.created_at).toLocaleDateString('id-ID', {
              day: '2-digit',
              month: 'short',
              year: 'numeric',
            }) : '-'}
          </div>
          <div className="kpi-sub">Terdaftar di RateScope</div>
        </TiltCard>

        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">Login Terakhir</div>
          <div className="kpi-value" style={{ fontSize: '1.05rem' }}>
            {user?.last_login_at
              ? new Date(user.last_login_at).toLocaleString('id-ID')
              : 'Sesi pertama'}
          </div>
          <div className="kpi-sub">Aktivitas autentikasi terbaru</div>
        </TiltCard>

        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">Skenario Simulasi Tersimpan</div>
          <div className="kpi-value">
            <CountUpNumber value={simulasiCount} decimals={0} />
          </div>
          <div className="kpi-sub">
            {user?.role === 'investor' || user?.role === 'analis'
              ? 'Skenario bobot pribadimu'
              : 'Total simulasi milikmu'}
          </div>
        </TiltCard>
      </div>

      <div className="grid-2">
        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Informasi Profil Dasar</h3>
          </div>
          {profileErr && <div className="alert alert-error">{profileErr}</div>}
          {profileMsg && <div className="alert alert-success">{profileMsg}</div>}

          <form onSubmit={handleProfileSave}>
            <div className="form-group">
              <label className="form-label">Email Akun</label>
              <input
                type="email"
                className="form-control"
                value={user?.email || ''}
                disabled
                title="Email tidak dapat diubah dari halaman profil mandiri"
              />
            </div>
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
              />
            </div>
            <button type="submit" className="btn btn-primary" disabled={savingProfile}>
              {savingProfile ? 'Menyimpan...' : 'Simpan Perubahan Profil'}
            </button>
          </form>
        </div>

        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Ganti Kata Sandi Mandiri</h3>
          </div>
          {passErr && <div className="alert alert-error">{passErr}</div>}
          {passMsg && <div className="alert alert-success">{passMsg}</div>}

          <form onSubmit={handlePasswordSave}>
            <div className="form-group">
              <label className="form-label">Kata Sandi Lama</label>
              <input
                type="password"
                className="form-control"
                value={passwordLama}
                onChange={(e) => setPasswordLama(e.target.value)}
                required
                maxLength={128}
                placeholder="Masukkan kata sandi saat ini"
              />
            </div>
            <div className="form-group">
              <label className="form-label">Kata Sandi Baru</label>
              <input
                type="password"
                className="form-control"
                value={passwordBaru}
                onChange={(e) => setPasswordBaru(e.target.value)}
                required
                minLength={8}
                maxLength={128}
                placeholder="Minimal 8 karakter (huruf dan angka)"
              />
            </div>
            <div className="form-group">
              <label className="form-label">Konfirmasi Kata Sandi Baru</label>
              <input
                type="password"
                className="form-control"
                value={konfirmasiPassword}
                onChange={(e) => setKonfirmasiPassword(e.target.value)}
                required
                minLength={8}
                maxLength={128}
                placeholder="Ulangi kata sandi baru"
              />
            </div>
            <button type="submit" className="btn btn-dark" disabled={savingPassword}>
              {savingPassword ? 'Memperbarui...' : 'Perbarui Kata Sandi'}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
