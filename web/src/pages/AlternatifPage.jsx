import React, { useEffect, useState, useCallback } from 'react';
import { apiRequest } from '../services/api';
import Modal from '../components/Modal';

const EMPTY_FORM = {
  kode_alternatif: '',
  nama_bank: '',
  nama_produk: '',
  kategori_bank: 'konvensional',
  dijamin_lps: true,
  keterangan: '',
  is_active: true,
};

export default function AlternatifPage() {
  const [items, setItems] = useState([]);
  const [search, setSearch] = useState('');
  const [kategori, setKategori] = useState('');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [modalError, setModalError] = useState('');
  const [success, setSuccess] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const [form, setForm] = useState(EMPTY_FORM);

  const loadData = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const qs = new URLSearchParams();
      if (search) qs.set('search', search);
      if (kategori) qs.set('kategori', kategori);
      const res = await apiRequest(`/api/v1/alternatif?${qs.toString()}`);
      setItems(res.data || []);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, [search, kategori]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const openCreate = () => {
    setEditingId(null);
    setForm(EMPTY_FORM);
    setModalOpen(true);
    setError('');
    setModalError('');
    setSuccess('');
  };

  const openEdit = (item) => {
    setEditingId(item.id);
    setForm({
      kode_alternatif: item.kode_alternatif,
      nama_bank: item.nama_bank,
      nama_produk: item.nama_produk,
      kategori_bank: item.kategori_bank,
      dijamin_lps: item.dijamin_lps,
      keterangan: item.keterangan || '',
      is_active: item.is_active,
    });
    setModalOpen(true);
    setError('');
    setModalError('');
    setSuccess('');
  };

  const handleSave = async (e) => {
    e.preventDefault();
    if (saving) return;
    setModalError('');
    setSaving(true);
    try {
      if (editingId) {
        await apiRequest(`/api/v1/alternatif/${editingId}`, {
          method: 'PUT',
          body: JSON.stringify(form),
        });
        setSuccess('Alternatif bank berhasil diperbarui.');
      } else {
        await apiRequest('/api/v1/alternatif', {
          method: 'POST',
          body: JSON.stringify(form),
        });
        setSuccess('Alternatif bank baru berhasil ditambahkan.');
      }
      setModalOpen(false);
      await loadData();
    } catch (err) {
      setModalError(err.message);
    } finally {
      setSaving(false);
    }
  };

  const handleSoftDelete = async (item) => {
    if (!window.confirm(`Arsipkan alternatif ${item.kode_alternatif} - ${item.nama_bank}?`)) return;
    setError('');
    setSuccess('');
    try {
      await apiRequest(`/api/v1/alternatif/${item.id}`, { method: 'DELETE' });
      setSuccess(`Alternatif ${item.kode_alternatif} berhasil diarsipkan.`);
      await loadData();
    } catch (err) {
      setError(err.message);
    }
  };

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Master Alternatif Bank</h1>
          <p className="page-header-sub">
            Kelola produk deposito bank konvensional, syariah, dan digital yang dievaluasi di RateScope.
          </p>
        </div>
        <div className="page-header-actions">
          <button className="btn btn-primary" onClick={openCreate}>
            + Tambah Bank
          </button>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Daftar Alternatif Produk Deposito Bank</h3>
          <span className="badge badge-navy">{items.length} Produk</span>
        </div>

        <div className="form-grid" style={{ marginBottom: 16 }}>
          <input
            type="text"
            className="form-control"
            placeholder="Cari kode, nama bank, atau produk..."
            maxLength={100}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <select
            className="form-control"
            value={kategori}
            onChange={(e) => setKategori(e.target.value)}
          >
            <option value="">Semua Kategori Bank</option>
            <option value="konvensional">Konvensional</option>
            <option value="syariah">Syariah</option>
            <option value="digital">Digital</option>
          </select>
        </div>

        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Kode</th>
                <th>Nama Bank</th>
                <th>Nama Produk</th>
                <th>Kategori</th>
                <th>Penjaminan LPS</th>
                <th>Status</th>
                <th className="text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr>
                  <td colSpan={7} className="text-center">Memuat data...</td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={7} className="text-center">Tidak ada alternatif bank ditemukan.</td>
                </tr>
              ) : (
                items.map((item) => (
                  <tr key={item.id}>
                    <td><strong>{item.kode_alternatif}</strong></td>
                    <td>{item.nama_bank}</td>
                    <td>{item.nama_produk}</td>
                    <td style={{ textTransform: 'capitalize' }}>{item.kategori_bank}</td>
                    <td>
                      <span className={item.dijamin_lps ? 'badge badge-emerald' : 'badge badge-amber'}>
                        {item.dijamin_lps ? 'Dijamin LPS' : 'Non-LPS'}
                      </span>
                    </td>
                    <td>
                      <span className={item.is_active ? 'badge badge-teal' : 'badge badge-red'}>
                        {item.is_active ? 'Aktif' : 'Nonaktif'}
                      </span>
                    </td>
                    <td className="text-right">
                      <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                        <button className="btn btn-outline btn-sm" onClick={() => openEdit(item)}>
                          Ubah
                        </button>
                        <button className="btn btn-danger btn-sm" onClick={() => handleSoftDelete(item)}>
                          Arsipkan
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      <Modal
        isOpen={modalOpen}
        onClose={() => setModalOpen(false)}
        title={editingId ? 'Ubah Alternatif Bank' : 'Tambah Alternatif Bank'}
      >
        {modalError && <div className="alert alert-error">{modalError}</div>}
        <form onSubmit={handleSave}>
              <div className="form-grid">
                <div className="form-group">
                  <label className="form-label">Kode Alternatif</label>
                  <input
                    className="form-control"
                    value={form.kode_alternatif}
                    onChange={(e) => setForm({ ...form, kode_alternatif: e.target.value.toUpperCase() })}
                    required
                    minLength={2}
                    maxLength={20}
                    pattern="[A-Za-z0-9_-]{2,20}"
                    title="2–20 karakter (huruf, angka, '-' atau '_')"
                    placeholder="Contoh: A4"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Kategori Bank</label>
                  <select
                    className="form-control"
                    value={form.kategori_bank}
                    onChange={(e) => setForm({ ...form, kategori_bank: e.target.value })}
                  >
                    <option value="konvensional">Konvensional</option>
                    <option value="syariah">Syariah</option>
                    <option value="digital">Digital</option>
                  </select>
                </div>
              </div>
              <div className="form-group">
                <label className="form-label">Nama Bank</label>
                <input
                  className="form-control"
                  value={form.nama_bank}
                  onChange={(e) => setForm({ ...form, nama_bank: e.target.value })}
                  required
                  minLength={3}
                  maxLength={150}
                />
              </div>
              <div className="form-group">
                <label className="form-label">Nama Produk Deposito</label>
                <input
                  className="form-control"
                  value={form.nama_produk}
                  onChange={(e) => setForm({ ...form, nama_produk: e.target.value })}
                  required
                  minLength={3}
                  maxLength={150}
                />
              </div>
              <div className="form-group">
                <label className="form-label">Keterangan</label>
                <input
                  className="form-control"
                  value={form.keterangan}
                  onChange={(e) => setForm({ ...form, keterangan: e.target.value })}
                  maxLength={500}
                />
              </div>
              <div style={{ display: 'flex', gap: 20, marginBottom: 16 }}>
                <label>
                  <input
                    type="checkbox"
                    checked={form.dijamin_lps}
                    onChange={(e) => setForm({ ...form, dijamin_lps: e.target.checked })}
                  />{' '}
                  Dijamin LPS
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={form.is_active}
                    onChange={(e) => setForm({ ...form, is_active: e.target.checked })}
                  />{' '}
                  Aktif dalam Evaluasi
                </label>
              </div>
              <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                <button type="button" className="btn btn-outline" onClick={() => setModalOpen(false)}>
                  Batal
                </button>
                <button type="submit" className="btn btn-primary" disabled={saving}>
                  {saving ? 'Menyimpan...' : 'Simpan Alternatif'}
                </button>
              </div>
            </form>
      </Modal>
    </div>
  );
}
