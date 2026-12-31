// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { KnowledgeService, Meaning, type Added } from '../../api/localai/internal/api';
import { State, type Progress } from '../../api/localai/internal/downloads';
import { Answer, Set as KnowledgeSet, type Reply, type Source } from '../../api/localai/internal/knowledge';
import { CallError, messageOf, unwrap } from '../../lib/call';
import { Store } from '../../lib/store';
import { t } from '../../lib/translate';
import type { KnowledgeAdding } from '../../lib/use-app-event';
import type { CallState } from '../../lib/use-call';

export type Outcome = { status: 'running' } | { status: 'stopped' } | { status: 'failed'; code: string; message: string } | { status: 'done'; reply: Reply };
/** A question to a set and what became of it. */
export type Exchange = { id: number; question: string; outcome: Outcome; /** When it was asked. */ at: string; /** Under which number Go keeps it; 0 while it does not. */ kept: number };

export type KnowledgeState = {
  list: CallState<KnowledgeSet[]>;
  /** The documents, by set. */
  sources: Record<string, CallState<Source[]>>;
  /** The questions, by set, the newest first. Those that were answered are kept by Go, others only until the app is closed. */
  exchanges: Record<string, Exchange[]>;
  /** Why the earlier questions of a set could not be read. */
  unread: Record<string, string>;
  /** The sets that get documents now. Null until the first one is read: the person is still choosing. */
  adding: Record<string, KnowledgeAdding | null>;
  /** How documents are searched. Null until it is known. */
  meaning: Meaning | null;
};

export const isRunning = ({ outcome }: Exchange) => outcome.status === 'running';

/** It lives above the pages, so a question or a long scan goes on while the person looks elsewhere. */
export class KnowledgeStore extends Store<KnowledgeState> {
  private newest = new Map<string, number>();
  private calls = new Map<number, { cancel: () => unknown }>();
  private asked = 0;
  private known = new Set<string>(); // sets whose earlier questions are here

  constructor() {
    super({ list: { status: 'loading' }, sources: {}, exchanges: {}, unread: {}, adding: {}, meaning: null });
  }

  load = async () => {
    const list = await this.latest('', unwrap<KnowledgeSet[]>(KnowledgeService.List(), []));
    if (list) this.set({ list });
  };

  /** When this fails the page is as if only words were looked for, which always works. */
  loadMeaning = async () => {
    const meaning = await this.latest('meaning', unwrap(KnowledgeService.Meaning(), new Meaning()));
    if (meaning?.status === 'ready') this.set({ meaning: meaning.data });
  };

  loadSources = async (set: string) => {
    const sources = await this.latest(set, unwrap<Source[]>(KnowledgeService.Sources(set), []));
    if (sources) this.set({ sources: { ...this.state.sources, [set]: sources } });
  };

  /** Earlier questions are read once. After that every change comes through here. */
  loadAnswers = async (set: string) => {
    if (this.known.has(set)) return;
    this.known.add(set);
    const { [set]: _why, ...unread } = this.state.unread;
    try {
      const answers = await unwrap<Answer[]>(KnowledgeService.Answers(set), []);
      const here = this.state.exchanges[set] ?? [];
      const older = answers.filter(({ id }) => !here.some(({ kept }) => kept === id)).map(({ id, question, reply, created_at }): Exchange => ({ id, question, outcome: { status: 'done', reply }, at: created_at, kept: id }));
      this.set({ unread, exchanges: { ...this.state.exchanges, [set]: [...here, ...older] } });
    } catch (error) {
      this.known.delete(set);
      this.set({ unread: { ...unread, [set]: messageOf(error) } });
    }
  };

  /** Deletes one question with its answer. */
  forget = async (set: string, { id, kept }: Exchange) => {
    if (kept) await unwrap(KnowledgeService.Forget(kept), false);
    this.set({ exchanges: { ...this.state.exchanges, [set]: (this.state.exchanges[set] ?? []).filter((one) => one.id !== id) } });
    await this.load();
  };

  /** Deletes all questions of a set but the one that is being answered. The set and its documents stay. */
  forgetAll = async (set: string) => {
    await unwrap(KnowledgeService.ForgetAll(set), false);
    this.set({ exchanges: { ...this.state.exchanges, [set]: (this.state.exchanges[set] ?? []).filter(isRunning) } });
    await this.load();
  };

  onChanged = ({ set }: { set: string }) => {
    void this.load();
    void this.loadMeaning();
    if (this.state.sources[set]) void this.loadSources(set);
  };

  /** A model that came may be the one that finds by meaning. */
  onProgress = ({ state }: Progress) => {
    if (state === State.Done) void this.loadMeaning();
  };

  onAdding = (now: KnowledgeAdding) => {
    if (!(now.set in this.state.adding)) return; // its end was told already
    this.set({ adding: { ...this.state.adding, [now.set]: now } });
    if (now.file > 1) void this.loadSources(now.set); // the one before it is in the set now
  };

  /** Answers with the new set, which is in the list already. */
  create = async (name: string, about: string): Promise<string> => {
    const made = await unwrap(KnowledgeService.Create(name, about), new KnowledgeSet());
    const { list } = this.state;
    this.set({ list: { status: 'ready', data: [made, ...(list.status === 'ready' ? list.data.filter(({ id }) => id !== made.id) : [])] } });
    void this.load();
    return made.id;
  };

  rename = async (set: string, name: string, about: string) => {
    await unwrap(KnowledgeService.Rename(set, name, about), false);
    await this.load();
  };

  remove = async (set: string) => {
    await unwrap(KnowledgeService.Delete(set), false);
    this.stop(set);
    this.known.delete(set);
    const { [set]: _sources, ...sources } = this.state.sources;
    const { [set]: _exchanges, ...exchanges } = this.state.exchanges;
    this.set({ sources, exchanges });
    await this.load();
  };

  drop = async (set: string, source: string) => {
    await unwrap(KnowledgeService.Drop(set, source), false);
    await Promise.all([this.loadSources(set), this.load()]);
  };

  /** Null when the person chose nothing. */
  add = async (set: string): Promise<Added | null> => {
    this.set({ adding: { ...this.state.adding, [set]: null } });
    try {
      return await unwrap(KnowledgeService.AddFiles(set), null);
    } finally {
      const { [set]: _done, ...adding } = this.state.adding;
      this.set({ adding });
    }
  };

  ask = async (set: string, question: string) => {
    const before = this.state.exchanges[set] ?? [];
    if (before.some(isRunning)) return;
    const id = --this.asked; // below the numbers of those that Go keeps
    this.set({ exchanges: { ...this.state.exchanges, [set]: [{ id, question, outcome: { status: 'running' }, at: new Date().toISOString(), kept: 0 }, ...before] } });
    const call = KnowledgeService.Ask(set, question);
    this.calls.set(id, call);
    let outcome: Outcome;
    let kept = 0;
    try {
      const answer = await unwrap(call, new Answer());
      kept = answer.id;
      outcome = { status: 'done', reply: answer.reply };
    } catch (error) {
      const { code, message } = error instanceof CallError ? error : { code: 'unexpected', message: t('error.unexpected') };
      outcome = code === 'stopped' ? { status: 'stopped' } : { status: 'failed', code, message };
    }
    this.calls.delete(id);
    this.finish(set, id, outcome, kept);
    if (kept) void this.load(); // it tells how many there are
  };

  /** Asks the same question once more, in place of the try that came to nothing. */
  again = (set: string, { id, question }: Exchange) => {
    const all = this.state.exchanges[set] ?? [];
    if (all.some(isRunning)) return;
    this.set({ exchanges: { ...this.state.exchanges, [set]: all.filter((one) => one.id !== id) } });
    void this.ask(set, question);
  };

  stop = (set: string) => {
    const running = this.state.exchanges[set]?.find(isRunning);
    if (!running) return;
    this.finish(set, running.id, { status: 'stopped' });
    this.calls.get(running.id)?.cancel();
  };

  /** Only a question that still waits takes an answer: one that comes after the stop is nobody's any more. */
  private finish(set: string, id: number, outcome: Outcome, kept = 0) {
    const all = this.state.exchanges[set];
    if (!all?.some((one) => one.id === id && isRunning(one))) return;
    this.set({ exchanges: { ...this.state.exchanges, [set]: all.map((one) => (one.id === id ? { ...one, outcome, kept } : one)) } });
  }

  /** Null when the same was asked for again in the meantime. */
  private async latest<T>(what: string, call: Promise<T>): Promise<CallState<T> | null> {
    const mine = (this.newest.get(what) ?? 0) + 1;
    this.newest.set(what, mine);
    let state: CallState<T>;
    try {
      state = { status: 'ready', data: await call };
    } catch (error) {
      state = { status: 'failed', message: messageOf(error) };
    }
    return this.newest.get(what) === mine ? state : null;
  }
}
