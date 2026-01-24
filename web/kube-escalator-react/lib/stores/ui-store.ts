import { create } from 'zustand';

interface UIState {
  sidebarCollapsed: boolean;
  darkMode: boolean;
  activeAlertsCount: number;
  toggleSidebar: () => void;
  setSidebarCollapsed: (collapsed: boolean) => void;
  setDarkMode: (dark: boolean) => void;
  updateAlertsCount: (count: number) => void;
}

export const useUIStore = create<UIState>((set) => ({
  sidebarCollapsed: false,
  darkMode: false,
  activeAlertsCount: 0,

  toggleSidebar: () => set((state) => ({ sidebarCollapsed: !state.sidebarCollapsed })),

  setSidebarCollapsed: (collapsed) => set({ sidebarCollapsed: collapsed }),

  setDarkMode: (dark) => {
    set({ darkMode: dark });
    if (typeof window !== 'undefined') {
      if (dark) {
        document.documentElement.classList.add('dark');
      } else {
        document.documentElement.classList.remove('dark');
      }
      localStorage.setItem('darkMode', String(dark));
    }
  },

  updateAlertsCount: (count) => set({ activeAlertsCount: count }),
}));
