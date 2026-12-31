import { Followed, NewsService, NewsView } from '../../api/localai/internal/api';
import { Filter, Summary, type Item, type Paper, type Site } from '../../api/localai/internal/news';
import { CallError, messageOf, unwrap } from '../../lib/call';
import { Store } from '../../lib/store';
import { t } from '../../lib/translate';
import type { CallState } from '../../lib/use-call';

const PAGE = 50; // articles that are shown at first, and more each time

export type NewsState = {
  view: CallState<NewsView>;
  filter: Filter;
  /** An update of all websites runs. */
  working: boolean;
  /** Websites that are being added now. */
  adding: number;
  /** The article that is being summarized. */
  writing: number | null;
  /** Articles whose summary is open. */
  open: Record<number, boolean>;
  /** Why an article has no summary. */
  faults: Record<number, { code: string; message: string }>;
};

/** The app gets something from the followed websites now, so it does not work offline. */
export const isFetching = ({ working, adding, writing }: NewsState) => working || adding > 0 || writing !== null;

export const ALL = new Filter();

/** It lives above the pages, so an update or a summary goes on while the person looks elsewhere. */
export class NewsStore extends Store<NewsState> {
  private asked = 0;
  private most = PAGE;
  private call: { cancel: () => unknown } | null = null;

  constructor() {
    super({ view: { status: 'loading' }, filter: ALL, working: false, adding: 0, writing: null, open: {}, faults: {} });
  }

  load = async () => {
    const mine = ++this.asked;
    let view: CallState<NewsView>;
    try {
      view = { status: 'ready', data: await unwrap(NewsService.View(this.state.filter, this.most), new NewsView()) };
    } catch (error) {
      view = { status: 'failed', message: messageOf(error) };
    }
    if (mine !== this.asked) return; // something newer was asked for
    const { filter } = this.state;
    if (view.status === 'ready') {
      const { sites, topics } = view.data;
      // What was chosen may be followed no longer.
      if ((filter.site && !sites.some(({ id }) => id === filter.site)) || (filter.topic && !topics.some(({ id }) => id === filter.topic))) return this.choose(ALL);
      this.set({ view, working: view.data.working });
    } else this.set({ view });
  };

  onChanged = () => void this.load();
  onState = ({ working }: { working: boolean }) => this.set({ working });

  choose = async (filter: Filter) => {
    this.most = PAGE;
    this.set({ filter });
    await this.load();
  };

  more = async () => {
    this.most += PAGE;
    await this.load();
  };

  update = async () => {
    this.set({ working: true });
    try {
      await unwrap(NewsService.Update(), false);
    } finally {
      await this.load(); // it knows whether another update still runs
    }
  };

  papers = (): Promise<Paper[]> => Promise.resolve(NewsService.Papers()).then((list) => list ?? [], () => []);

  /** Answers with the website, or with the name of another one it leads to, which has to be allowed first. */
  follow = async (address: string, subdomains: boolean, also: string[]): Promise<{ ask: string; site?: Site }> => {
    this.set({ adding: this.state.adding + 1 });
    try {
      const { site, ask } = await unwrap(NewsService.Follow(address, subdomains, also), new Followed());
      if (ask) return { ask };
      await this.load();
      const { view } = this.state;
      return { ask: '', site: view.status === 'ready' ? view.data.sites.find(({ id }) => id === site) : undefined };
    } finally {
      this.set({ adding: this.state.adding - 1 });
    }
  };

  allowMoved = async ({ id, moved }: Site) => {
    await unwrap(NewsService.AllowMoved(id, moved), false);
    await this.update();
  };

  unfollow = async (site: number) => {
    await unwrap(NewsService.Unfollow(site), false);
    await this.load();
  };

  saveTopic = async (id: number, name: string, words: string) => {
    await unwrap(NewsService.SaveTopic(id, name, words), false);
    await this.load();
  };

  dropTopic = async (id: number) => {
    await unwrap(NewsService.DropTopic(id), false);
    await this.load();
  };

  read = async (item: number) => void (await unwrap(NewsService.Open(item), false));

  seenAll = async () => {
    await unwrap(NewsService.SeenAll(this.state.filter), false);
    await this.load();
  };

  toggle = (item: number) => this.set({ open: { ...this.state.open, [item]: !this.state.open[item] } });

  summarize = async ({ id }: Item) => {
    if (this.state.writing !== null) return;
    const { [id]: _before, ...faults } = this.state.faults;
    this.set({ writing: id, faults });
    const call = NewsService.Summarize(id);
    this.call = call;
    try {
      await unwrap(call, new Summary());
      await this.load();
      this.set({ open: { ...this.state.open, [id]: true } });
    } catch (error) {
      const { code, message } = error instanceof CallError ? error : { code: 'unexpected', message: t('error.unexpected') };
      // After "Dừng" there is nothing to explain.
      if (code !== 'stopped' && this.call === call) this.set({ faults: { ...this.state.faults, [id]: { code, message } } });
    } finally {
      if (this.call === call) this.finish();
    }
  };

  stop = () => {
    const { call } = this;
    this.finish();
    call?.cancel();
  };

  private finish() {
    this.call = null;
    this.set({ writing: null });
  }
}
