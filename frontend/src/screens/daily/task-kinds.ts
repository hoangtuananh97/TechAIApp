import { t } from '../../lib/translate';

/** The kinds of internal/daily. */
export const KINDS = ['meeting', 'contact', 'document', 'paperwork', 'personal', 'other'] as const;
export type Kind = (typeof KINDS)[number];

export const asKind = (kind: string): Kind => KINDS.find((one) => one === kind) ?? 'other';
export const kindName = (kind: string) => t(`daily.kind_${asKind(kind)}`);
