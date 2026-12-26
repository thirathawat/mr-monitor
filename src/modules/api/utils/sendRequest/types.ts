/** One request of the API. */
export interface SendRequestParams {
  method: 'GET' | 'POST' | 'PUT' | 'DELETE';
  /** Below `/api`, with every ID in it encoded. */
  path: string;
  /** Sent as JSON. */
  body?: unknown;
  /** Cancels the request. */
  signal?: AbortSignal;
}
