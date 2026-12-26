import type { ProblemCode } from 'modules/api/types';

/**
 * How every request of this module rejects, unless it was cancelled.
 *
 * @example
 * ```ts
 * if (error instanceof ApiError) showProblem(error.code)
 * ```
 */
export default class ApiError extends Error {
  override readonly name = 'ApiError';

  constructor(readonly code: ProblemCode) {
    super(code);
  }
}
