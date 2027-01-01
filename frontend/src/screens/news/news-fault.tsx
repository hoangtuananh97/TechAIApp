import { useContext } from 'react';
import { Button } from '../../components/button';
import { OpenModels } from '../../lib/open-models';
import { t } from '../../lib/translate';
import type { Fault } from './news-store';

const NEEDS_MODEL = ['no_model', 'no_engine'];

/** Why the model could not do something, and the way to a model when there is none. */
export function NewsFault({ fault: { code, message } }: { fault: Fault }) {
  const openModels = useContext(OpenModels);
  return (
    <div role="alert" className="mt-2 flex flex-wrap items-center gap-2 text-[13px] text-error">
      <span>{message}</span>
      {NEEDS_MODEL.includes(code) && <Button size="sm" onClick={openModels}>{t('news.to_models')}</Button>}
    </div>
  );
}
