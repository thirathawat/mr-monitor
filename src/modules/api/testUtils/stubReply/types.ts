/** What the stubbed server replies. */
export interface StubReplyParams {
  /** Sent as JSON; a reply without it has no body. */
  body?: unknown;
  status?: number;
}

/** A request the code under test has sent. */
export interface SentRequest {
  url: string;
  method?: string;
  body?: unknown;
}
