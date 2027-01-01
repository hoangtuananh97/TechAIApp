import { Globe, Hash, Pencil, Plus, Trash2, TriangleAlert } from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';
import type { Paper, Site, Topic } from '../../api/localai/internal/news';
import { Button } from '../../components/button';
import { LoadFailed, Loading } from '../../components/call-state';
import { Card } from '../../components/card';
import { useConfirm } from '../../components/confirm-dialog';
import { Fold } from '../../components/fold';
import { IconButton } from '../../components/icon-button';
import { ListRow } from '../../components/list-row';
import { NumberField } from '../../components/number-field';
import { SettingRow } from '../../components/setting-row';
import { SiteLine } from '../../components/site-line';
import { StateIcon } from '../../components/state-icon';
import { Switch } from '../../components/switch';
import { PagePanel } from '../../layout/page-panel';
import { messageOf } from '../../lib/call';
import { useSetting, useSettings } from '../../lib/settings-context';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useNews, useNewsStore } from './news-context';
import { TopicDialog } from './topic-dialog';
import { topicIdeas } from './topic-ideas';
import { useFollow } from './use-follow';

export function FollowPage({ onBack }: { onBack: () => void }) {
  return <PagePanel title={t('news.follow')} subtitle={t('news.follow_text')} onBack={onBack} focusTitle><NewsSettings /></PagePanel>;
}

/** What the person follows, and whether the app looks at it by itself. It is in the settings of the app too. */
export function NewsSettings() {
  const store = useNewsStore();
  const view = useNews((state) => state.view);
  useEffect(() => void store.load(), [store]);
  return (
    <>
      {view.status === 'loading' && <Loading />}
      {view.status === 'failed' && <LoadFailed message={view.message} onRetry={() => void store.load()} />}
      {view.status === 'ready' && (
        <>
          <Topics topics={view.data.topics} />
          <Sites sites={view.data.sites} />
          <ByItself />
        </>
      )}
    </>
  );
}

function Topics({ topics }: { topics: Topic[] }) {
  const store = useNewsStore();
  const confirm = useConfirm();
  const { run } = useAction();
  const { busy, run: add } = useAction();
  const [edited, setEdited] = useState<Topic | 'new' | null>(null);
  const left = topicIdeas().filter(({ name }) => !topics.some((topic) => topic.name === name));
  const drop = async ({ id, name }: Topic) => {
    const yes = await confirm({ title: t('news.topic_drop_title'), text: t('news.topic_drop_text'), thing: { icon: Hash, title: name, detail: '' }, confirmLabel: t('news.topic_drop') });
    if (yes) await run(() => store.dropTopic(id));
  };
  return (
    <Card title={t('news.topics')} actions={<Button size="sm" icon={Plus} onClick={() => setEdited('new')}>{t('news.topic_add')}</Button>}>
      {topics.length === 0 && <p className="mb-3 text-[13px] text-text-secondary">{t('news.topics_none')}</p>}
      {topics.map((topic) => (
        <ListRow key={topic.id} icon={Hash} tone="accent" title={topic.name} detail={topic.words || t('news.topic_by_name')}>
          <IconButton size="sm" icon={Pencil} label={t('news.topic_edit_one', { name: topic.name })} onClick={() => setEdited(topic)} />
          <IconButton size="sm" icon={Trash2} label={t('news.topic_drop_one', { name: topic.name })} onClick={() => void drop(topic)} />
        </ListRow>
      ))}
      {left.length > 0 && (
        <Quick label={t('news.papers_left')}>
          {left.map(({ name, words }) => <Button key={name} size="sm" icon={Plus} disabled={busy} onClick={() => void add(() => store.saveTopic(0, name, words))}>{name}</Button>)}
        </Quick>
      )}
      {edited && <TopicDialog topic={edited === 'new' ? undefined : edited} onClose={() => setEdited(null)} />}
    </Card>
  );
}

/** What can be added with one click. */
function Quick({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center gap-2 border-t border-border pt-3">
      <span className="text-[13px] text-text-secondary">{label}</span>
      {children}
    </div>
  );
}

function Sites({ sites }: { sites: Site[] }) {
  const store = useNewsStore();
  const confirm = useConfirm();
  const { follow, allow } = useFollow();
  const { run } = useAction();
  const [papers, setPapers] = useState<Paper[]>([]);
  const [adding, setAdding] = useState('');
  useEffect(() => void store.papers().then(setPapers), [store]);
  const left = papers.filter(({ name }) => !sites.some((site) => site.name === name));

  const add = async () => {
    let asks: { address: string; subdomains: boolean; ask: string } | null = null;
    await confirm({
      title: t('news.site_add'),
      text: t('news.site_add_text'),
      field: {
        label: t('sites.address'),
        placeholder: t('news.address_example'),
        submit: async (address, subdomains) => {
          try {
            const { ask } = await store.follow(address, subdomains, []);
            if (ask) asks = { address, subdomains, ask };
            return null;
          } catch (error) {
            return messageOf(error);
          }
        },
      },
      also: { label: t('news.site_subdomains'), hint: t('news.site_subdomains_hint'), checked: false },
      confirmLabel: t('news.site_add_yes'),
    });
    // The question about another website comes when this dialog is closed.
    const { address, subdomains, ask } = asks ?? { address: '', subdomains: false, ask: '' };
    if (ask) await allow(address, subdomains, [], ask);
  };
  const addPaper = async (host: string) => {
    setAdding(host);
    await follow(host);
    setAdding('');
  };
  const drop = async ({ id, name, host }: Site) => {
    const yes = await confirm({ title: t('news.site_drop_title'), text: t('news.site_drop_text'), thing: { icon: Globe, title: name, detail: host }, confirmLabel: t('news.site_drop') });
    if (yes) await run(() => store.unfollow(id));
  };
  const goOn = async (site: Site) => {
    const yes = await confirm({ title: t('news.ask_title'), text: t('news.moved_text', { name: site.name }), thing: { icon: Globe, title: site.moved, detail: t('news.ask_detail') }, confirmLabel: t('news.ask_yes') });
    if (yes) await run(() => store.allowMoved(site));
  };
  return (
    <Card title={t('news.sites')} actions={<Button size="sm" icon={Plus} onClick={() => void add()}>{t('news.site_add')}</Button>}>
      <div className="flex flex-col gap-3">
        {sites.length === 0 && <p className="text-[13px] text-text-secondary">{t('news.sites_none')}</p>}
        {sites.map((site) => (
          <SiteLine key={site.id} host={site.name} detail={site.reason_vi || t(site.by_links ? 'news.site_links' : site.subdomains ? 'news.site_all' : 'news.site_feed')}>
            {site.moved ? <Button size="sm" onClick={() => void goOn(site)}>{t('news.moved_decide')}</Button> : site.error && <StateIcon icon={TriangleAlert} tone="slow" label={t('news.site_trouble')} />}
            <IconButton size="sm" icon={Trash2} label={t('news.site_drop_one', { name: site.name })} onClick={() => void drop(site)} />
          </SiteLine>
        ))}
        {[left.filter(({ tech }) => !tech), left.filter(({ tech }) => tech)].map((some, tech) => some.length > 0 && (
          <Quick key={tech} label={t(tech ? 'news.technology_left' : 'news.papers_left')}>
            {some.map(({ host, name }) => <Button key={host} size="sm" icon={Plus} loading={adding === host} disabled={adding !== ''} onClick={() => void addPaper(host)}>{name}</Button>)}
          </Quick>
        ))}
      </div>
    </Card>
  );
}

function ByItself() {
  const { save } = useSettings();
  const on = useSetting('news.auto_update') === true;
  const pictures = useSetting('news.pictures') === true;
  const hours = useSetting('news.every_hours');
  return (
    <>
      <Card>
        <SettingRow title={t('news.auto')} hint={t('news.auto_hint', { n: String(hours ?? 3) })}>
          <Switch label={t('news.auto')} checked={on} onChange={(next) => void save('news.auto_update', next)} />
        </SettingRow>
        <SettingRow title={t('news.pictures')} hint={t('news.pictures_hint')}>
          <Switch label={t('news.pictures')} checked={pictures} onChange={(next) => void save('news.pictures', next)} />
        </SettingRow>
      </Card>
      <Fold title={t('news.advanced')}>
        <div className="grid grid-cols-2 gap-4">
          <NumberSetting name="news.every_hours" label={t('news.every_hours')} unit={t('news.hours')} least={1} most={24} />
          <NumberSetting name="news.keep_days" label={t('news.keep_days')} unit={t('news.days')} least={1} most={90} />
        </div>
      </Fold>
    </>
  );
}

type NumberProps = { name: string; label: string; unit: string; least: number; most: number };

/** What is typed is saved as soon as it is a number that fits. */
function NumberSetting({ name, label, unit, least, most }: NumberProps) {
  const { save } = useSettings();
  const kept = useSetting(name);
  const [typed, setTyped] = useState<{ value: number | undefined } | null>(null);
  const change = (value: number | undefined) => {
    setTyped({ value });
    if (value !== undefined && Number.isInteger(value) && value >= least && value <= most) void save(name, value);
  };
  return <NumberField label={label} unit={unit} whole least={least} most={most} value={typed ? typed.value : typeof kept === 'number' ? kept : undefined} onChange={change} />;
}
