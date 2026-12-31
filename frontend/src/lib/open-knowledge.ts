import { createContext } from 'react';

/** Leads to the knowledge sets, from any depth. */
export const OpenKnowledge = createContext<() => void>(() => {});
