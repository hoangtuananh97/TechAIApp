import { Followed, NewsService, NewsView } from '../../api/localai/internal/api';
import { Filter, Period, Reviewed, Summary, type Item, type Paper, type Site } from '../../api/localai/internal/news';
import { CallError, messageOf, unwrap } from '../../lib/call';
import { Store } from '../../lib/store';
import { t } from '../../lib/translate';
import type { CallState } from '../../lib/use-call';

const PAGE = 50; // articles that are shown at first, and more each time

export type NewsState = {
  view: CallState<NewsView>;
  filter: Filter;
  /** The time whose most important articles are shown. */
  period: Period;
  /** An update of all websites runs. */
  working: boolean;
  /** Websites that are being added now. */
  adding: number;
  /** The article that is being summarized. */
  writing: number | null;
  /** How many articles the model has looked at since the person asked it to. */
  reviewing: { done: number; of: number } | null;
  /** Why it could not. */
  reviewFault: Fault | null;
  /** Articles whose summary is open. */
  open: Record<number, boolean>;
  /** The pictures of articles, by number. Empty when one cannot be shown. */
  pictures: Record<number, string>;
  /** Pictures that are being fetched from their websites now. */
  loading: number;
  /** Why an article has no summary. */
  faults: Record<number, Fault>;
};

export type Fault = { code: string; message: string };
const faultOf = (error: unknown): Fault => (error instanceof CallError ? error : { code: 'unexpected', message: t('error.unexpected') });

/** The app gets something from the followed websites now, so it does not work offline. */
export const isFetching = ({ working, adding, loading, writing }: NewsState) => working || adding > 0 || loading > 0 || writing !== null;

export const ALL = new Filter();

/** It lives above the pages, so an update or a summary goes on while the person looks elsewhere. */
export class NewsStore extends Store<NewsState> {
  private asked = 0;
  private most = PAGE;
  private wanted = new Set<number>(); // articles whose picture was asked for
  private call: { cancel: () => unknown } | null = null;
  private review: { cancel: () => unknown } | null = null;

  constructor() {
    super({ view: { status: 'loading' }, filter: ALL, period: Period.Day, working: false, adding: 0, writing: null, reviewing: null, reviewFault: null, open: {}, pictures: {}, loading: 0, faults: {} });
  }

  load = async () => {
    const mine = ++this.asked;
    let view: CallState<NewsView>;
    try {
      view = { status: 'ready', data: await unwrap(NewsService.View(this.state.filter, this.state.period, this.most), new NewsView()) };
    } catch (error) {
      view = { status: 'failed', message: messageOf(error) };
    }
    if (mine !== this.asked) return; // something newer was asked for
    const { filter } = this.state;
    if (view.status === 'ready') {
      const { sites, topics } = view.data;
      const gone = (filter.site && !sites.some(({ id }) => id === filter.site)) || (filter.topic && !topics.some(({ id }) => id === filter.topic)) || (filter.tech && !sites.some(({ tech }) => tech));
      // What was chosen may be followed no longer.
      if (gone) return this.choose(ALL);
      this.set({ view, working: view.data.working });
    } else this.set({ view });
  };

  onChanged = () => void this.load();
  onState = ({ working }: { working: boolean }) => {
    this.set({ working });
    if (working) return;
    // The network may be there again, so pictures that did not come are asked for once more.
    const all = Object.entries(this.state.pictures);
    for (const [item, src] of all) if (!src) this.wanted.delete(Number(item));
    this.set({ pictures: Object.fromEntries(all.filter(([, src]) => src)) });
  };

  choose = async (filter: Filter) => {
    this.most = PAGE;
    this.set({ filter });
    await this.load();
  };

  choosePeriod = async (period: Period) => {
    this.most = PAGE;
    this.set({ period });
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

  /** Asks once for each picture. A picture that does not come is no reason to say anything. */
  loadPicture = async (item: number, kept: boolean) => {
    if (this.wanted.has(item)) return;
    this.wanted.add(item);
    const one = kept ? 0 : 1; // what is on this computer already is not fetched
    this.set({ loading: this.state.loading + one });
    const src = await unwrap(NewsService.Picture(item), '').catch(() => '');
    this.set({ loading: this.state.loading - one, pictures: { ...this.state.pictures, [item]: src } });
  };

  toggle = (item: number) => this.set({ open: { ...this.state.open, [item]: !this.state.open[item] } });

  summarize = async ({ id }: Item) => {
    if (this.state.writing !== null || this.state.reviewing) return;
    const { [id]: _before, ...faults } = this.state.faults;
    this.set({ writing: id, faults });
    const call = NewsService.Summarize(id);
    this.call = call;
    try {
      await unwrap(call, new Summary());
      await this.load();
      this.set({ open: { ...this.state.open, [id]: true } });
    } catch (error) {
      const { code, message } = faultOf(error);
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

  onReview = (reviewing: { done: number; of: number }) => {
    if (this.review) this.set({ reviewing });
  };

  /** Lets the model look at the articles that are shown. Answers with what came out, or null when it was stopped or could not. */
  askModel = async (): Promise<Reviewed | null> => {
    if (this.state.writing !== null || this.state.reviewing) return null;
    this.set({ reviewing: { done: 0, of: 0 }, reviewFault: null });
    const call = NewsService.Review(this.state.filter, this.state.period);
    this.review = call;
    try {
      const out = await unwrap(call, new Reviewed());
      await this.load();
      return this.review === call ? out : null;
    } catch (error) {
      const fault = faultOf(error);
      if (fault.code !== 'stopped' && this.review === call) this.set({ reviewFault: { code: fault.code, message: fault.message } });
      return null;
    } finally {
      if (this.review === call) this.endReview();
    }
  };

  stopModel = () => {
    const { review } = this;
    this.endReview();
    review?.cancel();
  };

  private endReview() {
    this.review = null;
    this.set({ reviewing: null });
  }

  private finish() {
    this.call = null;
    this.set({ writing: null });
  }
}
