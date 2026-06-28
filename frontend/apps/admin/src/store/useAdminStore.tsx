"use client";

import { createContext, useContext, useRef } from "react";
import { createStore, useStore } from "zustand";

export interface AdminState {
  activeTab: string;
  selectedAssessmentId: string | null;
  submissionQueryId: string | null;
  forceEvaluation: boolean;
  candidateQueryId: string | null;
  setActiveTab: (tab: string) => void;
  setSelectedAssessmentId: (id: string | null) => void;
  setSubmissionQueryId: (id: string | null) => void;
  setForceEvaluation: (force: boolean) => void;
  setCandidateQueryId: (id: string | null) => void;
}

export type AdminStoreApi = ReturnType<typeof createAdminStore>;

export const createAdminStore = (initProps?: Partial<AdminState>) => {
  return createStore<AdminState>()((set) => ({
    activeTab: "overview",
    selectedAssessmentId: null,
    submissionQueryId: null,
    forceEvaluation: false,
    candidateQueryId: null,
    ...initProps,
    setActiveTab: (tab) => set({ activeTab: tab }),
    setSelectedAssessmentId: (id) => set({ selectedAssessmentId: id }),
    setSubmissionQueryId: (id) => set({ submissionQueryId: id }),
    setForceEvaluation: (force) => set({ forceEvaluation: force }),
    setCandidateQueryId: (id) => set({ candidateQueryId: id }),
  }));
};

export const AdminStoreContext = createContext<AdminStoreApi | null>(null);

export interface AdminStoreProviderProps {
  children: React.ReactNode;
}

export function AdminStoreProvider({ children }: AdminStoreProviderProps) {
  const storeRef = useRef<AdminStoreApi>(null);
  if (!storeRef.current) {
    storeRef.current = createAdminStore();
  }
  return (
    <AdminStoreContext.Provider value={storeRef.current}>{children}</AdminStoreContext.Provider>
  );
}

export const useAdminStore = <T = AdminState>(selector?: (state: AdminState) => T): T => {
  const store = useContext(AdminStoreContext);
  if (!store) {
    throw new Error("useAdminStore must be used within an AdminStoreProvider");
  }
  return useStore(store, selector || ((s) => s as unknown as T));
};
