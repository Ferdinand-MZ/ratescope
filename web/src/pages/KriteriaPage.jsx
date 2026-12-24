import React, { useEffect, useState, useCallback } from 'react';
import { apiRequest } from '../services/api';
import Modal from '../components/Modal';

const EMPTY_FORM = {
  kode_kriteria: '',
  nama_kriteria: '',
  sifat: 'benefit',
  bobot: '0.1000',
  satuan: '',
  deskripsi: '',
  urutan: 4,
  is_active: true,
};

export default function KriteriaPage() {
  const [items, setItems] = useState([]);
  const [batchWeights, setBatchWeights] = useState({});
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [savingWeights, setSavingWeights] = useState(false);
  const [error, setError] = useState('');
  const [modalError, setModalError] = useState('');
  const [success, setSuccess] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const [form, setForm] = useState(EMPTY_FORM);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await apiRequest('/api/v1/kriteria');
      const list = res.data || [];
      setItems(list);
      const map = {};
      list.forEach((k) => {
        if (k.is_active) map[k.id] = Number(k.bobot).toFixed(4);
      });
      setBatchWeights(map);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const activeItems = items.filter((k) => k.is_active);
  const totalBasisPoints = activeItems.reduce((acc, k) => {
    const val = parseFloat(batchWeights[k.id] ?? k.bobot);
    return acc + (Number.isFinite(val) ? Math.round(val * 10000) : 0);
  }, 0);
  const hasInvalidWeight = activeItems.some((k) => {
    const val = parseFloat(batchWeights[k.id] ?? k.bobot);
    return !Number.isFinite(val) || val <= 0 || val > 1;
  });
  const totalWeightStr = (totalBasisPoints / 10000).toFixed(4);
  const isWeightExact = totalBasisPoints === 10000 && !hasInvalidWeight;
  const meterColor = isWeightExact
    ? 'var(--green)'
    : totalBasisPoints > 10000
    ? 'var(--red)'
    : 'var(--amber)';

  const handleSaveBatchWeights = async () => {
    if (savingWeights) return;
    setError('');
    setSuccess('');
    setSavingWeights(true);
    try {
      const weights = activeItems.map((k) => ({
        kriteria_id: k.id,
        bobot: String(batchWeights[k.id] ?? k.bobot),
      }));
      const res = await apiRequest('/api/v1/kriteria/bobot', {
        method: 'PUT',
        body: JSON.stringify({ weights }),
      });
      setSuccess(res.message);
      await loadData();
    } catch (err) {
      setError(err.message);
    } finally {
      setSavingWeights(false);
    }
  };

  const openCreate = () => {
    setEditingId(null);
    setForm({ ...EMPTY_FORM, urutan: items.length + 1 });
    setModalError('');
    setError('');
    setSuccess('');
    setModalOpen(true);
  };

  const openEdit = (k) => {
    setEditingId(k.id);
    setForm({
      kode_kriteria: k.kode_kriteria,
      nama_kriteria: k.nama_kriteria,
      sifat: k.sifat,
      bobot: Number(k.bobot).toFixed(4),
      satuan: k.satuan,
      deskripsi: k.deskripsi || '',
      urutan: k.urutan,
      is_active: k.is_active,
    });
    setModalError('');
    setError('');
    setSuccess('');
    setModalOpen(true);
  };

  const handleSave = async (e) => {
    e.preventDefault();
    if (saving) return;
    setModalError('');
    setSuccess('');
    setSaving(true);
    try {
      const payload = { ...form, urutan: Number(form.urutan), bobot: String(form.bobot) };
      if (editingId) {
        await apiRequest(`/api/v1/kriteria/${editingId}`, {
          method: 'PUT',
          body: JSON.stringify(payload),
        });
        setSuccess('Kriteria berhasil diperbarui.');
      } else {
        await apiRequest('/api/v1/kriteria', {
          method: 'POST',
          body: JSON.stringify(payload),
        });
        setSuccess('Kriteria baru berhasil ditambahkan.');
      }
      setModalOpen(false);
      await loadData();
    } catch (err) {
      setModalError(err.message);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (k) => {
    if (!window.confirm(`Arsipkan kriteria ${k.kode_kriteria} - ${k.nama_kriteria}?`)) return;
    setError('');
    setSuccess('');
    try {
      await apiRequest(`/api/v1/kriteria/${k.id}`, { method: 'DELETE' });
      setSuccess(`Kriteria ${k.kode_kriteria} berhasil diarsipkan.`);
      await loadData();
    } catch (err) {
      setError(err.message);
    }
  };

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Master Kriteria &amp; Bobot</h1>
          <p className="page-header-sub">
            Atur sifat benefit/cost dan pastikan total bobot seluruh kriteria aktif tepat 1.0000.
          </p>
        </div>
        <div className="page-header-actions">
          <button className="btn btn-outline" onClick={openCreate}>
            + Tambah Kriteria
          </button>
          <button
            className="btn btn-green"
            disabled={!isWeightExact || activeItems.length < 2 || savingWeights}
            onClick={handleSaveBatchWeights}
          >
            {savingWeights ? 'Menyimpan...' : 'Simpan Bobot'}
          </button>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Live Weight Meter &amp; Editor Bobot Batch</h3>
        </div>

        <div className={`weight-meter ${isWeightExact ? 'is-valid' : ''}`}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span>
              Total Bobot Kriteria Aktif:{' '}
              <strong className="tabular-nums" style={{ fontSize: '1.1rem' }}>
                {totalWeightStr}
              </strong>{' '}
              / 1.0000
            </span>
            <span className={`badge ${isWeightExact ? 'badge-emerald' : totalBasisPoints > 10000 ? 'badge-red' : 'badge-amber'}`}>
              {isWeightExact ? 'Valid (Tepat 1.0000)' : totalBasisPoints > 10000 ? 'Melebihi 1.0000' : 'Kurang dari 1.0000'}
            </span>
          </div>
          <div className="meter-bar-bg">
            <div
              className="meter-bar-fill"
              style={{
                width: `${Math.min(100, (totalBasisPoints / 10000) * 100)}%`,
                background: meterColor,
              }}
            />
          </div>
        </div>

        <div className="card-header">
          <h3 className="card-title">Daftar Kriteria Penilaian</h3>
          <span className="badge badge-navy">{activeItems.length} Kriteria Aktif</span>
        </div>

        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Urutan</th>
                <th>Kode</th>
                <th>Nama Kriteria</th>
                <th>Sifat</th>
                <th>Satuan</th>
                <th>Editor Bobot (W)</th>
                <th>Status</th>
                <th className="text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={8} className="text-center">Memuat kriteria...</td></tr>
              ) : items.length === 0 ? (
                <tr><td colSpan={8} className="text-center">Tidak ada kriteria ditemukan.</td></tr>
              ) : (
                items.map((k) => (
                  <tr key={k.id}>
                    <td>{k.urutan}</td>
                    <td><strong>{k.kode_kriteria}</strong></td>
                    <td>{k.nama_kriteria}</td>
                    <td>
                      <span className={`badge ${k.sifat === 'benefit' ? 'badge-emerald' : 'badge-amber'}`}>
                        {k.sifat.toUpperCase()}
                      </span>
                    </td>
                    <td>{k.satuan}</td>
                    <td style={{ width: 150 }}>
                      {k.is_active ? (
                        <input
                          type="number"
                          step="0.0001"
                          min="0.0001"
                          max="1"
                          className="form-control tabular-nums"
                          value={batchWeights[k.id] ?? ''}
                          onChange={(e) =>
                            setBatchWeights({ ...batchWeights, [k.id]: e.target.value })
                          }
                        />
                      ) : (
                        <span>{Number(k.bobot).toFixed(4)}</span>
                      )}
                    </td>
                    <td>
                      <span className={`badge ${k.is_active ? 'badge-teal' : 'badge-red'}`}>
                        {k.is_active ? 'Aktif' : 'Nonaktif'}
                      </span>
                    </td>
                    <td className="text-right">
                      <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                        <button className="btn btn-outline btn-sm" onClick={() => openEdit(k)}>
                          Ubah
                        </button>
                        <button className="btn btn-danger btn-sm" onClick={() => handleDelete(k)}>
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
        title={editingId ? 'Ubah Kriteria' : 'Tambah Kriteria'}
      >
        {modalError && <div className="alert alert-error">{modalError}</div>}
        <form onSubmit={handleSave}>
              <div className="form-grid">
                <div className="form-group">
                  <label className="form-label">Kode Kriteria</label>
                  <input
                    className="form-control"
                    value={form.kode_kriteria}
                    onChange={(e) => setForm({ ...form, kode_kriteria: e.target.value.toUpperCase() })}
                    required
                    minLength={2}
                    maxLength={20}
                    pattern="[A-Za-z0-9_-]{2,20}"
                    title="2–20 karakter (huruf, angka, '-' atau '_')"
                    placeholder="C4"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Sifat</label>
                  <select
                    className="form-control"
                    value={form.sifat}
                    onChange={(e) => setForm({ ...form, sifat: e.target.value })}
                  >
                    <option value="benefit">Benefit (Semakin besar semakin baik)</option>
                    <option value="cost">Cost (Semakin kecil semakin baik)</option>
                  </select>
                </div>
              </div>
              <div className="form-group">
                <label className="form-label">Nama Kriteria</label>
                <input
                  className="form-control"
                  value={form.nama_kriteria}
                  onChange={(e) => setForm({ ...form, nama_kriteria: e.target.value })}
                  required
                  minLength={3}
                  maxLength={150}
                />
              </div>
              <div className="form-grid">
                <div className="form-group">
                  <label className="form-label">Satuan</label>
                  <input
                    className="form-control"
                    value={form.satuan}
                    onChange={(e) => setForm({ ...form, satuan: e.target.value })}
                    required
                    minLength={1}
                    maxLength={50}
                    placeholder="% p.a. / Juta Rupiah / Bulan"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Bobot Awal</label>
                  <input
                    type="number"
                    step="0.0001"
                    min="0.0001"
                    max="1"
                    className="form-control tabular-nums"
                    value={form.bobot}
                    onChange={(e) => setForm({ ...form, bobot: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Urutan</label>
                  <input
                    type="number"
                    min="1"
                    max="100"
                    className="form-control tabular-nums"
                    value={form.urutan}
                    onChange={(e) => setForm({ ...form, urutan: e.target.value })}
                    required
                  />
                </div>
              </div>
              <div className="form-group">
                <label className="form-label">Deskripsi</label>
                <input
                  className="form-control"
                  value={form.deskripsi}
                  onChange={(e) => setForm({ ...form, deskripsi: e.target.value })}
                  maxLength={500}
                />
              </div>
              <label style={{ display: 'block', marginBottom: 16 }}>
                <input
                  type="checkbox"
                  checked={form.is_active}
                  onChange={(e) => setForm({ ...form, is_active: e.target.checked })}
                />{' '}
                Kriteria Aktif
              </label>
              <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                <button type="button" className="btn btn-outline" onClick={() => setModalOpen(false)}>Batal</button>
                <button type="submit" className="btn btn-primary" disabled={saving}>
                  {saving ? 'Menyimpan...' : 'Simpan Kriteria'}
                </button>
              </div>
            </form>
      </Modal>
    </div>
  );
}
