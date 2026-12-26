import { describe, expect, it } from 'vitest';
import {
  BranchState,
  MergeRequestState,
  PERIODS,
  RefusalCode,
  Role,
  Step,
} from 'modules/api/constants';
import readSample from 'modules/api/testUtils/readSample';

describe('refusal codes', () => {
  it('should be those of the server', () => {
    expect(Object.values(RefusalCode)).toEqual(
      readSample('refusal-codes.json'),
    );
  });
});

describe('words and periods', () => {
  it('should be those of the server', () => {
    expect({
      branchStates: Object.values(BranchState),
      periods: PERIODS,
      roles: Object.values(Role),
      states: Object.values(MergeRequestState),
      steps: Object.values(Step),
    }).toEqual(readSample('words.json'));
  });
});
