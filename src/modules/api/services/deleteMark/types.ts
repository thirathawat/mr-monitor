import type { MarkKind } from 'modules/api/types';

export interface DeleteMarkParams {
  kind: MarkKind;
  /** The merge request. */
  id: string;
}
