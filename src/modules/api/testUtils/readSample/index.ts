import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { SAMPLES_FOLDER } from 'modules/api/testUtils/constants';

/**
 * Reads a body that the specs of the server read too.
 *
 * @param name - Path below the samples folder, such as `responses/queue.json`
 *
 * @example
 * ```ts
 * readSample('responses/queue.json')
 * ```
 */
export default function readSample(name: string): unknown {
  return JSON.parse(readFileSync(resolve(SAMPLES_FOLDER, name), 'utf8'));
}
