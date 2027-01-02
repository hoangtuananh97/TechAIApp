import { useState } from 'react';
import { TextField } from '../../components/text-field';
import { readHour } from '../../lib/read-hour';
import { useSetting, useSettings } from '../../lib/settings-context';
import { t } from '../../lib/translate';

type Props<T> = { name: string; label: string; /** Undefined when the text is no such value. */ read: (text: string) => T | undefined; wrong: string };

/**
 * A setting that is typed. It is saved when the person is done with the field, never on the way:
 * "9" for "90" days would delete old work, and "1" for "17:30" would write the report at once.
 */
function TypedSetting<T extends string | number>({ name, label, read, wrong }: Props<T>) {
  const { save } = useSettings();
  const kept = useSetting(name);
  const [typed, setTyped] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  const done = () => {
    if (typed === null) return;
    const value = read(typed);
    setFailed(value === undefined);
    if (value === undefined) return;
    setTyped(null);
    if (value !== kept) void save(name, value);
  };
  const change = (text: string) => {
    setTyped(text);
    setFailed(false);
  };
  return <TextField label={label} value={typed ?? String(kept ?? '')} onChange={change} onDone={done} error={failed ? wrong : undefined} />;
}

export const HourSetting = ({ name, label }: { name: string; label: string }) => <TypedSetting name={name} label={label} read={(text) => readHour(text) || undefined} wrong={t('daily.no_hour')} />;

type NumberProps = { name: string; label: string; least: number; most: number };

export function NumberSetting({ name, label, least, most }: NumberProps) {
  const read = (text: string) => {
    const value = /^\s*\d+\s*$/.test(text) ? Number(text) : -1;
    return value >= least && value <= most ? value : undefined;
  };
  return <TypedSetting name={name} label={label} read={read} wrong={t('daily.from_to', { from: String(least), to: String(most) })} />;
}
