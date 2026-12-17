import React, { createContext, useContext, useState, useEffect, useCallback } from 'react';
import { apiRequest, setCSRFToken } from '../services/api';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [simulasiCount, setSimulasiCount] = useState(0);
  const [loading, setLoading] = useState(true);
  const [currentPath, setCurrentPath] = useState(() => window.location.pathname || '/');

  const navigate = useCallback((path) => {
    if (path !== window.location.pathname) {
      window.history.pushState({}, '', path);
    }
    setCurrentPath(path);
  }, []);

  useEffect(() => {
    const onPopState = () => setCurrentPath(window.location.pathname || '/');
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, []);

  const refreshMe = useCallback(async () => {
    try {
      const res = await apiRequest('/api/v1/auth/me');
      setUser(res.user);
      setSimulasiCount(res.jumlah_simulasi ?? 0);
      setCSRFToken(res.csrf_token);
    } catch {
      setUser(null);
      setSimulasiCount(0);
      setCSRFToken('');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refreshMe();
  }, [refreshMe]);

  const login = async (email, password) => {
    const res = await apiRequest('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
    setUser(res.user);
    setCSRFToken(res.csrf_token);
    navigate('/dashboard');
    refreshMe();
    return res.user;
  };

  const register = async (nama_lengkap, email, password) => {
    return apiRequest('/api/v1/auth/register', {
      method: 'POST',
      body: JSON.stringify({ nama_lengkap, email, password }),
    });
  };

  const logout = async () => {
    try {
      await apiRequest('/api/v1/auth/logout', { method: 'POST' });
    } catch {
      // ignore session expiration on logout
    }
    setUser(null);
    setSimulasiCount(0);
    setCSRFToken('');
    navigate('/login');
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        simulasiCount,
        loading,
        currentPath,
        navigate,
        login,
        register,
        logout,
        refreshMe,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}
