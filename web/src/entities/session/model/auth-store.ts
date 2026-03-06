import { create } from 'zustand';

type User = {
  id: string;
  email: string;
  role: string;
  fullName?: string;
};

type AuthState = {
  token: string;
  user: User | null;
  setAuth: (token: string, user: User) => void;
  logout: () => void;
};

const tokenFromStorage = localStorage.getItem('token') ?? '';
const userFromStorage = localStorage.getItem('user');

export const useAuthStore = create<AuthState>((set) => ({
  token: tokenFromStorage,
  user: userFromStorage ? JSON.parse(userFromStorage) : null,
  setAuth: (token, user) => {
    localStorage.setItem('token', token);
    localStorage.setItem('user', JSON.stringify(user));
    set({ token, user });
  },
  logout: () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    set({ token: '', user: null });
  }
}));

export type { User };
