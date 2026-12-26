import * as v from 'valibot';
import {
  LocalProblemCode,
  REFUSAL_SCHEMA,
  RefusalCode,
} from 'modules/api/constants';
import ApiError from 'modules/api/utils/ApiError';
import { REPLY_TIMEOUT_MS } from './constants';
import type { SendRequestParams } from './types';

/**
 * Sends a request and checks the reply against the contract.
 *
 * @throws {ApiError} When the server refuses, does not reply in time or breaks
 *   the contract
 * @throws The reason of `signal` when the caller cancelled
 *
 * @example
 * ```ts
 * sendRequest({ method: 'GET', path: '/queue', signal, schema: QUEUE_SCHEMA })
 * ```
 */
export default async function sendRequest<Schema extends v.GenericSchema>({
  schema,
  ...request
}: SendRequestParams & { schema: Schema }): Promise<v.InferOutput<Schema>> {
  const { isOk, text } = await fetchReply(request);
  const body = parseJson(text);
  if (!isOk) {
    const refusal = v.safeParse(REFUSAL_SCHEMA, body);
    throw new ApiError(
      refusal.success ? refusal.output.error.code : RefusalCode.Unexpected,
    );
  }
  const reply = v.safeParse(schema, body);
  if (!reply.success) {
    throw new ApiError(LocalProblemCode.ReplyUnreadable);
  }
  return reply.output;
}

async function fetchReply({ method, path, body, signal }: SendRequestParams) {
  try {
    const response = await fetch(`/api${path}`, {
      method,
      ...(body !== undefined && {
        body: JSON.stringify(body),
        headers: { 'Content-Type': 'application/json' },
      }),
      signal: AbortSignal.any([
        ...(signal ? [signal] : []),
        AbortSignal.timeout(REPLY_TIMEOUT_MS),
      ]),
    });
    return { isOk: response.ok, text: await response.text() };
  } catch {
    signal?.throwIfAborted();
    throw new ApiError(LocalProblemCode.NoReply);
  }
}

function parseJson(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}
