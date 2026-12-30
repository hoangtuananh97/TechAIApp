import type { FileRef, RunView } from '../../api/localai/internal/flow';
import { filesIn } from './form-values';
import { isRecord, kindOfNode, readWire, type Graph } from './graph';

const READERS = ['doc.read', 'id.read'];

/** The chosen files that go into each node that reads documents or ID cards. */
export function readFiles(graph: Graph, view: RunView): { node: string; files: FileRef[] }[] {
  const form: unknown = view.options?.form;
  return graph.nodes.filter(({ type }) => READERS.includes(kindOfNode(type))).map(({ id }) => {
    const from = graph.edges.map(readWire).find((wire) => wire.to === id && wire.in === 'f')?.from ?? '';
    return { node: id, files: isRecord(form) ? filesIn(form[from]) : [] };
  });
}
