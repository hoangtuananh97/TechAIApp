import { useCallback } from 'react';
import { DailyService } from '../../api/localai/internal/api';
import { unwrap } from '../../lib/call';
import { useCall } from '../../lib/use-call';

/** As in internal/api/daily.go; empty while it is not known. */
export type NoticeState = '' | 'on' | 'off' | 'refused' | 'unavailable';

const ask = async () => (await unwrap(DailyService.NoticeState(), '')) as NoticeState;

/** Whether the system reminds the person. Only turning it on lets the system ask them. */
export function useNotices() {
  const { state, change } = useCall(ask);
  const turn = useCallback(
    async (on: boolean) => {
      const next = (await unwrap(DailyService.SwitchNotices(on), '')) as NoticeState;
      change(() => next);
      return next;
    },
    [change],
  );
  return { notices: state.status === 'ready' ? state.data : '', turn } as const;
}
