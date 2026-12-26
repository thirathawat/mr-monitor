import type { InferOutput } from 'valibot';
import type {
  BRANCH_SCHEMA,
  FLOW_SCHEMA,
  ITEM_SCHEMA,
  LocalProblemCode,
  MarkKind,
  QUEUE_SCHEMA,
  RefusalCode,
  Step,
} from './constants';

type ValueOf<T> = T[keyof T];

export type Step = ValueOf<typeof Step>;
export type MarkKind = ValueOf<typeof MarkKind>;
export type ProblemCode =
  ValueOf<typeof RefusalCode> | ValueOf<typeof LocalProblemCode>;

/** A merge request with what has to happen next. */
export type Item = InferOutput<typeof ITEM_SCHEMA>;
export type Queue = InferOutput<typeof QUEUE_SCHEMA>;

export type Branch = InferOutput<typeof BRANCH_SCHEMA>;
/** The watched branches by the ID of a merge request. */
export type Deliveries = Record<string, Branch[]>;

/** How fast the merge requests of the viewer got merged. */
export type Flow = InferOutput<typeof FLOW_SCHEMA>;
export type FlowSummary = Flow['current'];
export type FlowDay = Flow['days'][number];
export type FlowMergeRequest = Flow['slowest'][number];
