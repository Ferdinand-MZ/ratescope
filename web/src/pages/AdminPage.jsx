import React, { useEffect, useState, useCallback } from 'react';
import { apiRequest } from '../services/api';
import { useAuth } from '../context/AuthContext';
import Modal from '../components/Modal';

export function AdminUsersPage() {
  const { user: currentUser } = useAuth();
  const [users, setUsers] = useState([]);
  const [modalOpen, setModalOpen] = useState(false);
  const [form, setForm] = useState({ nama_lengkap: '', email: '', password: '', role: 'analis', is_active: true });
  const [creating, setCreating] = useState(false);
  const [updatingId, setUpdatingId] = useState(null);
  const [error, setError] = useState('');
  const [modalError, setModalError] = useState('');
  const [success, setSuccess] = useState('');

  const loadUsers = useCallback(async () => {
    try {
      const res = await apiRequest('/api/v1/admin/users');
      setUsers(res.data || []);
    } catch (err) {
      setError(err.message);
    }
  }, []);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  const activeAdminCount = users.filter((u) => u.role === 'admin' && u.is_active).length;

  const handleCreate = async (e) => {
    e.preventDefault();
    if (creating) return;
    setModalError('');
    setSuccess('');
    setCreating(true);
    try {
      await apiRequest('/api/v1/admin/users', {
        method: 'POST',
        body: JSON.stringify(form),
      });
      setModalOpen(false);
      setForm({ nama_lengkap: '', email: '', password: '', role: 'analis', is_active: true });
      setSuccess('Akun pengguna baru berhasil dibuat dan siap digunakan.');
      await loadUsers();
    } catch (err) {
      setModalError(err.message);
    } finally {
      setCreating(false);
    }
  };

  const toggleActive = async (u) => {
    if (u.id === currentUser?.id || updatingId === u.id) return;
    setError('');
    setSuccess('');
    setUpdatingId(u.id);
    try {
      await apiRequest(`/api/v1/admin/users/${u.id}`, {
        method: 'PUT',
        body: JSON.stringify({
          nama_lengkap: u.nama_lengkap,
          role: u.role,
          is_active: !u.is_active,
        }),
      });
      setSuccess(
        !u.is_active
          ? `Akun ${u.email} telah diaktifkan kembali.`
          : `Akun ${u.email} dinonaktifkan dan sesi aktifnya langsung dihentikan.`
      );
      await loadUsers();
    } catch (err) {
      setError(err.message);
    } finally {
      setUpdatingId(null);
    }
  };

  const changeRole = async (u, role) => {
    if (u.id === currentUser?.id || updatingId === u.id) return;
    setError('');
    setSuccess('');
    setUpdatingId(u.id);
    try {
      await apiRequest(`/api/v1/admin/users/${u.id}`, {
        method: 'PUT',
        body: JSON.stringify({
          nama_lengkap: u.nama_lengkap,
          role,
          is_active: u.is_active,
        }),
      });
      setSuccess(`Peran ${u.email} diperbarui menjadi ${role}.`);
      await loadUsers();
    } catch (err) {
      setError(err.message);
    } finally {
      setUpdatingId(null);
    }
  };

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Manajemen Pengguna</h1>
          <p className="page-header-sub">
            Kelola akun dan peran RBAC. Proteksi aktif mencegah self-lockout dan penghapusan admin terakhir.
          </p>
        </div>
        <div className="page-header-actions">
          <button
            className="btn btn-primary"
            onClick={() => {
              setModalError('');
              setError('');
              setModalOpen(true);
            }}
          >
            + Tambah Pengguna
          </button>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Daftar Akun Pengguna</h3>
          <span className="badge badge-navy">{users.length} Pengguna</span>
        </div>

        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Nama Lengkap</th>
                <th>Email</th>
                <th>Peran</th>
                <th>Status</th>
                <th>Login Terakhir</th>
                <th className="text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {users.map((u) => {
                const isSelf = u.id === currentUser?.id;
                const isLastActiveAdmin = u.role === 'admin' && u.is_active && activeAdminCount <= 1;
                const roleDisabled = isSelf || isLastActiveAdmin || updatingId === u.id;
                const toggleDisabled = isSelf || (isLastActiveAdmin && u.is_active) || updatingId === u.id;

                const lockReason = isSelf
                  ? 'Demi keamanan, kamu tidak bisa mengubah peran atau menonaktifkan akun yang sedang dipakai login.'
                  : isLastActiveAdmin
                  ? 'Minimal harus ada 1 admin aktif yang tersisa di sistem.'
                  : '';

                return (
                  <tr key={u.id}>
                    <td>{u.id}</td>
                    <td>
                      <strong>{u.nama_lengkap}</strong>
                      {isSelf && (
                        <span
                          className="badge badge-emerald"
                          style={{ marginLeft: 8 }}
                          title={lockReason}
                        >
                          Akun Anda (aktif)
                        </span>
                      )}
                    </td>
                    <td>{u.email}</td>
                    <td>
                      <select
                        className="form-control"
                        style={{ width: 135 }}
                        value={u.role}
                        disabled={roleDisabled}
                        title={lockReason}
                        onChange={(e) => changeRole(u, e.target.value)}
                      >
                        <option value="admin">admin</option>
                        <option value="analis">analis</option>
                        <option value="investor">investor</option>
                      </select>
                    </td>
                    <td>
                      <span className={`badge ${u.is_active ? 'badge-emerald' : 'badge-red'}`}>
                        {u.is_active ? 'Aktif' : 'Nonaktif'}
                      </span>
                    </td>
                    <td>{u.last_login_at ? new Date(u.last_login_at).toLocaleString('id-ID') : '-'}</td>
                    <td className="text-right">
                      <button
                        className="btn btn-outline btn-sm"
                        disabled={toggleDisabled}
                        title={lockReason}
                        onClick={() => toggleActive(u)}
                      >
                        {isSelf
                          ? 'Akun Anda (aktif)'
                          : updatingId === u.id
                          ? 'Menyimpan...'
                          : u.is_active
                          ? 'Nonaktifkan'
                          : 'Aktifkan'}
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </div>

      <Modal
        isOpen={modalOpen}
        onClose={() => setModalOpen(false)}
        title="Tambah Pengguna Baru"
      >
        {modalError && <div className="alert alert-error">{modalError}</div>}
        <form onSubmit={handleCreate}>
              <div className="form-group">
                <label className="form-label">Nama Lengkap</label>
                <input
                  className="form-control"
                  value={form.nama_lengkap}
                  onChange={(e) => setForm({ ...form, nama_lengkap: e.target.value })}
                  required
                  minLength={3}
                  maxLength={150}
                />
              </div>
              <div className="form-group">
                <label className="form-label">Email</label>
                <input
                  type="email"
                  className="form-control"
                  value={form.email}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                  required
                  maxLength={255}
                />
              </div>
              <div className="form-grid">
                <div className="form-group">
                  <label className="form-label">Kata Sandi</label>
                  <input
                    type="password"
                    minLength={8}
                    maxLength={128}
                    className="form-control"
                    value={form.password}
                    onChange={(e) => setForm({ ...form, password: e.target.value })}
                    required
                    placeholder="Min. 8 karakter (huruf & angka)"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Peran</label>
                  <select
                    className="form-control"
                    value={form.role}
                    onChange={(e) => setForm({ ...form, role: e.target.value })}
                  >
                    <option value="admin">Admin</option>
                    <option value="analis">Analis</option>
                    <option value="investor">Investor</option>
                  </select>
                </div>
              </div>
              <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                <button type="button" className="btn btn-outline" onClick={() => setModalOpen(false)}>Batal</button>
                <button type="submit" className="btn btn-primary" disabled={creating}>
                  {creating ? 'Menyimpan...' : 'Simpan Pengguna'}
                </button>
              </div>
            </form>
      </Modal>
    </div>
  );
}

export function AdminAuditLogPage() {
  const [logs, setLogs] = useState([]);
  const [total, setTotal] = useState(0);
  const [aksiFilter, setAksiFilter] = useState('');
  const [tabelFilter, setTabelFilter] = useState('');
  const [diffLog, setDiffLog] = useState(null);
  const [error, setError] = useState('');

  const loadLogs = useCallback(async () => {
    try {
      const qs = new URLSearchParams({ limit: '50', offset: '0' });
      if (aksiFilter) qs.set('aksi', aksiFilter);
      if (tabelFilter) qs.set('nama_tabel', tabelFilter);
      const res = await apiRequest(`/api/v1/admin/audit-logs?${qs.toString()}`);
      setLogs(res.data || []);
      setTotal(res.total || 0);
    } catch (err) {
      setError(err.message);
    }
  }, [aksiFilter, tabelFilter]);

  useEffect(() => {
    loadLogs();
  }, [loadLogs]);

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Audit Trail Sistem</h1>
          <p className="page-header-sub">
            Catatan aktivitas kritis append-only beserta perbandingan JSONB data lama dan baru.
          </p>
        </div>
        <div className="page-header-actions">
          <span className="badge badge-navy">Total: {total} entri</span>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Log Audit Sistem (Append-Only)</h3>
        </div>

        <div className="form-grid" style={{ marginBottom: 16 }}>
          <select className="form-control" value={aksiFilter} onChange={(e) => setAksiFilter(e.target.value)}>
            <option value="">Semua Aksi</option>
            <option value="LOGIN_SUCCESS">LOGIN_SUCCESS</option>
            <option value="LOGIN_FAILED">LOGIN_FAILED</option>
            <option value="CREATE">CREATE</option>
            <option value="UPDATE">UPDATE</option>
            <option value="SOFT_DELETE">SOFT_DELETE</option>
            <option value="UPDATE_WEIGHTS">UPDATE_WEIGHTS</option>
            <option value="PUBLISH_SAW">PUBLISH_SAW</option>
            <option value="EXPORT_PDF">EXPORT_PDF</option>
            <option value="EXPORT_XLSX">EXPORT_XLSX</option>
            <option value="EXPORT_CSV">EXPORT_CSV</option>
          </select>
          <select className="form-control" value={tabelFilter} onChange={(e) => setTabelFilter(e.target.value)}>
            <option value="">Semua Tabel</option>
            <option value="users">users</option>
            <option value="alternatif_bank">alternatif_bank</option>
            <option value="kriteria">kriteria</option>
            <option value="nilai_alternatif">nilai_alternatif</option>
            <option value="evaluasi_saw">evaluasi_saw</option>
            <option value="simulasi_investor">simulasi_investor</option>
          </select>
        </div>

        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Waktu</th>
                <th>Pengguna</th>
                <th>Aksi</th>
                <th>Tabel / Record</th>
                <th>IP Address</th>
                <th className="text-right">Detail Diff</th>
              </tr>
            </thead>
            <tbody>
              {logs.length === 0 ? (
                <tr>
                  <td colSpan={6} className="text-center">Tidak ada log audit ditemukan.</td>
                </tr>
              ) : (
                logs.map((l) => (
                  <tr key={l.id}>
                    <td>{new Date(l.created_at).toLocaleString('id-ID')}</td>
                    <td>{l.user_email || '-'}</td>
                    <td><span className="badge badge-navy">{l.aksi}</span></td>
                    <td>{l.nama_tabel} {l.record_id ? `#${l.record_id}` : ''}</td>
                    <td>{l.ip_address}</td>
                    <td className="text-right">
                      <button className="btn btn-outline btn-sm" onClick={() => setDiffLog(l)}>
                        Lihat JSONB
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      <Modal
        isOpen={Boolean(diffLog)}
        onClose={() => setDiffLog(null)}
        title={diffLog ? `Diff Audit #${diffLog.id} (${diffLog.aksi} pada ${diffLog.nama_tabel})` : ''}
        maxWidth={820}
      >
        {diffLog && (
          <div className="diff-grid">
            <div>
              <strong>Data Lama (JSONB)</strong>
              <pre className="json-pre">
                {diffLog.data_lama_json ? JSON.stringify(diffLog.data_lama_json, null, 2) : 'null'}
              </pre>
            </div>
            <div>
              <strong>Data Baru (JSONB)</strong>
              <pre className="json-pre">
                {diffLog.data_baru_json ? JSON.stringify(diffLog.data_baru_json, null, 2) : 'null'}
              </pre>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
