import type { ItemAction } from './constants';

export type ItemAction = (typeof ItemAction)[keyof typeof ItemAction];
