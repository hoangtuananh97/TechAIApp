import { DailyService } from '../../api/localai/internal/api';
import { Edit, Task, View } from '../../api/localai/internal/daily';
import { messageOf, unwrap } from '../../lib/call';
import { Store } from '../../lib/store';
import type { CallState } from '../../lib/use-call';

export const STATES = ['todo', 'doing', 'done'] as const;
export type State = (typeof STATES)[number];
export const LEVELS = ['urgent', 'high', 'normal', 'low'] as const;
export type Level = (typeof LEVELS)[number];

export type DailyState = {
  view: CallState<View>;
  /** What is typed and not sent yet. It stays while the person looks elsewhere. */
  draft: string;
};

type Change = Partial<Pick<Task, 'state' | 'level'>>;

/** It lives above the pages, because the sidebar and the start page show a part of it. */
export class DailyStore extends Store<DailyState> {
  private asked = 0;
  private stored: CallState<View> = { status: 'loading' };
  /** Changes that are shown already but not stored yet. */
  private changes: { id: number; change: Change }[] = [];
  private line: Promise<unknown> = Promise.resolve();
  private held = false;
  private missed = false;

  constructor() {
    super({ view: { status: 'loading' }, draft: '' });
  }

  load = async () => {
    const mine = ++this.asked;
    let view: CallState<View>;
    try {
      view = { status: 'ready', data: await unwrap(DailyService.View(), new View()) };
    } catch (error) {
      view = { status: 'failed', message: messageOf(error) };
    }
    if (mine !== this.asked) return; // something newer was asked for
    this.stored = view;
    this.show();
  };

  onChanged = () => void this.load();

  /** While a card is dragged no other card moves, and the browser does not lose the one it holds. */
  hold = (held: boolean) => {
    this.held = held;
    if (!held && this.missed) this.show();
  };

  private show() {
    this.missed = this.held;
    if (this.held) return;
    const view = this.stored;
    if (view.status !== 'ready' || this.changes.length === 0) return this.set({ view });
    const tasks = view.data.tasks.map((task) => this.changes.filter(({ id }) => id === task.id).reduce((now, { change }) => new Task({ ...now, ...change }), task));
    this.set({ view: { status: 'ready', data: new View({ ...view.data, tasks }) } });
  }

  /** Shows a change at once and stores it after those before it. When it cannot be stored, everything is as before. */
  private async change(id: number, change: Change, store: () => Promise<unknown>) {
    const mine = { id, change };
    this.changes.push(mine);
    this.show();
    const before = this.line;
    const now = before.then(store);
    this.line = now.catch(() => {});
    try {
      await now;
      await this.load();
    } finally {
      this.changes = this.changes.filter((one) => one !== mine);
      this.show();
    }
  }

  move = (id: number, state: State) => this.change(id, { state }, () => unwrap(DailyService.Move(id, state), false));
  rank = (id: number, level: Level) => this.change(id, { level }, () => unwrap(DailyService.Rank(id, level), false));

  write = (draft: string) => this.set({ draft });

  /** Sends what is in the box. It leaves the box only when it is stored. */
  add = async () => {
    const { draft } = this.state;
    await unwrap(DailyService.Add(draft), 0);
    if (this.state.draft === draft) this.set({ draft: '' });
    await this.load();
  };

  save = async (edit: Edit) => {
    await (edit.id ? unwrap(DailyService.Save(edit), false) : unwrap(DailyService.Create(edit), 0));
    await this.load();
  };

  accept = async (id: number) => {
    await unwrap(DailyService.Accept(id), false);
    await this.load();
  };

  drop = async (id: number) => {
    await unwrap(DailyService.Drop(id), false);
    await this.load();
  };

  again = async (notes: number[]) => {
    for (const note of notes) await unwrap(DailyService.Again(note), false);
    await this.load();
  };
}

/** What comes first and is not done. */
export const firstOnes = ({ view }: DailyState): number => (view.status === 'ready' ? view.data.tasks.filter(({ group }) => group === 'now').length : 0);
