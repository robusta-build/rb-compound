// Unit tests of hooks/license.mjs, run by pass 3 of licensekey-sweep.test.sh.
// Design: features/compound-plugins-epic/license-key/license-key.design.md §Boundaries
// Requirements: R-LICENSEKEY-81
// Usage: LICENSEKEY_CHECKOUT=<rb-compound-checkout> node --test licensekey.test.mjs
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';

const checkout = process.env.LICENSEKEY_CHECKOUT;
assert.ok(checkout, 'LICENSEKEY_CHECKOUT is not set');
const lib = await import(pathToFileURL(join(checkout, 'hooks', 'license.mjs')).href);
const { readLicense, isInteractive, reminderText, reminder, REMINDER_ONE_IN } = lib;

const VALID = 'RBC-12345-ABCDE-6789Z-T';
const STARTUP = JSON.stringify({ source: 'startup' });
const INTERACTIVE = { CLAUDE_CODE_ENTRYPOINT: 'cli' };
const HIT = () => 0;
const MISS = () => 0.999;
const ABSENT_TEXT = 'rb-compound is the free version, for noncommercial use. Commercial license: https://robusta.build';
const REFUSED_PREFIX = 'rb-compound: the configured license number is refused (';
const REFUSED_SUFFIX = '). This is the free version, for noncommercial use. Commercial license: https://robusta.build';

function mulberry32(seed) {
  let a = seed;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

test('REMINDER_ONE_IN is 40', () => assert.equal(REMINDER_ONE_IN, 40));

test('test vectors of the number format', () => {
  assert.deepEqual(readLicense(VALID), { kind: 'valid' });
  assert.deepEqual(readLicense('rbc 12345 abcde 6789z t'), { kind: 'valid' });
  assert.deepEqual(readLicense('RBC–12345—ABCDE‐6789Z‑T'), { kind: 'valid' });
  assert.deepEqual(readLicense('RBC-00000-00000-00000-0'), { kind: 'valid' });
  assert.deepEqual(readLicense('RBC-12345-ABCDE-6789Z-U'), { kind: 'refused', reason: 'check' });
  assert.deepEqual(readLicense('RBX-12345-ABCDE-6789Z-T'), { kind: 'refused', reason: 'prefix' });
  assert.deepEqual(readLicense('RBC-1234-ABCDE-6789Z-T'), { kind: 'refused', reason: 'length' });
  assert.deepEqual(readLicense('RBC-12345-ABCDE-6789*-T'), { kind: 'refused', reason: 'character' });
});

test('absent: undefined, empty, blanks only, not a string', () => {
  for (const raw of [undefined, '', '  \t ', ' - - ', null, 42, {}]) {
    assert.deepEqual(readLicense(raw), { kind: 'absent' }, String(raw));
  }
});

test('a dash moved inside the number is not refused, a missing character is', () => {
  assert.deepEqual(readLicense('RBC-1234-5ABCDE-6789Z-T'), { kind: 'valid' });
  assert.equal(readLicense('RBC-12345-ABCDE-6789-T').reason, 'length');
});

test('isInteractive', () => {
  assert.equal(isInteractive({}), true);
  for (const e of ['cli', 'claude-vscode', 'claude-desktop']) assert.equal(isInteractive({ CLAUDE_CODE_ENTRYPOINT: e }), true, e);
  for (const e of ['sdk-cli', 'sdk-ts', 'sdk-py']) assert.equal(isInteractive({ CLAUDE_CODE_ENTRYPOINT: e }), false, e);
  assert.equal(isInteractive({ CI: 'true' }), false);
  assert.equal(isInteractive({ CI: '1' }), false);
  assert.equal(isInteractive({ CI: '0' }), true);
  assert.equal(isInteractive({ CI: 'false' }), true);
  assert.equal(isInteractive({ CI: 'FALSE' }), true);
});

test('reminderText: verbatim texts', () => {
  assert.equal(reminderText({ kind: 'absent' }), ABSENT_TEXT);
  const reasons = {
    prefix: 'it does not start with RBC',
    length: 'wrong number of characters',
    character: 'a character outside 0-9 and A-Z',
    check: 'wrong check character',
  };
  for (const [reason, words] of Object.entries(reasons)) {
    assert.equal(reminderText({ kind: 'refused', reason }), `${REFUSED_PREFIX}${words}${REFUSED_SUFFIX}`);
  }
});

test('forced hit and miss, with and without a valid number', () => {
  assert.equal(reminder(STARTUP, INTERACTIVE, HIT), ABSENT_TEXT);
  assert.equal(reminder(STARTUP, INTERACTIVE, MISS), undefined);
  const valid = { ...INTERACTIVE, CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER: VALID };
  assert.equal(reminder(STARTUP, valid, HIT), undefined);
  assert.equal(reminder(STARTUP, valid, MISS), undefined);
  const refused = { ...INTERACTIVE, CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER: 'RBC-12345-ABCDE-6789Z-U' };
  assert.match(reminder(STARTUP, refused, HIT), /wrong check character/);
});

test('the draw is called at most once, and only when the other conditions hold', () => {
  let calls = 0;
  const draw = () => { calls++; return 0.5; };
  reminder(STARTUP, INTERACTIVE, draw);
  assert.equal(calls, 1);
  calls = 0;
  reminder(JSON.stringify({ source: 'clear' }), INTERACTIVE, draw);
  reminder(STARTUP, { CI: 'true' }, draw);
  reminder(STARTUP, { ...INTERACTIVE, CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER: VALID }, draw);
  assert.equal(calls, 0);
});

test('10,000 seeded starts give about one reminder in 40', () => {
  const draw = mulberry32(2026);
  let count = 0;
  for (let i = 0; i < 10000; i++) if (reminder(STARTUP, INTERACTIVE, draw) !== undefined) count++;
  assert.ok(count >= 200 && count <= 300, `count ${count}`);
});

test('only startup draws', () => {
  for (const source of ['clear', 'compact', 'resume', 'fork']) {
    assert.equal(reminder(JSON.stringify({ source }), INTERACTIVE, HIT), undefined, source);
  }
  assert.equal(reminder('{}', INTERACTIVE, HIT), undefined);
});

test('non-interactive sessions never draw, interactive ones do', () => {
  for (const env of [{ CLAUDE_CODE_ENTRYPOINT: 'sdk-cli' }, { CLAUDE_CODE_ENTRYPOINT: 'sdk-ts' }, { CI: 'true' }]) {
    assert.equal(reminder(STARTUP, env, HIT), undefined, JSON.stringify(env));
  }
  for (const env of [{ CLAUDE_CODE_ENTRYPOINT: 'cli' }, { CLAUDE_CODE_ENTRYPOINT: 'claude-vscode' }, { CI: '0' }, { CI: 'false' }]) {
    assert.equal(typeof reminder(STARTUP, env, HIT), 'string', JSON.stringify(env));
  }
});

test('a refused text names the reason and never echoes the number', () => {
  const raw = 'rbc-12345-abcde-6789z-u';
  const text = reminder(STARTUP, { ...INTERACTIVE, CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER: raw }, HIT);
  assert.ok(text.includes('wrong check character'));
  for (const secret of [raw, 'RBC12345ABCDE6789ZU', '12345ABCDE6789Z', '12345', 'ABCDE']) {
    assert.ok(!text.includes(secret), secret);
  }
  assert.deepEqual(Object.keys(readLicense(raw)).sort(), ['kind', 'reason']);
});

test('reminder never throws on odd stdin', () => {
  const draw = HIT;
  for (const input of ['', '{', 'null', '[]', '"startup"', '42', 'x'.repeat(1024 * 1024)]) {
    assert.doesNotThrow(() => reminder(input, INTERACTIVE, draw));
    assert.equal(reminder(input, INTERACTIVE, draw), undefined);
  }
  assert.doesNotThrow(() => reminder(undefined, INTERACTIVE, draw));
  assert.doesNotThrow(() => reminder(STARTUP, {}, () => { throw new Error('draw'); }));
});

test('draw defaults to Math.random, read at call time', () => {
  const original = Math.random;
  try {
    Math.random = () => 0;
    assert.equal(reminder(STARTUP, INTERACTIVE), ABSENT_TEXT);
    Math.random = () => 0.999;
    assert.equal(reminder(STARTUP, INTERACTIVE), undefined);
  } finally {
    Math.random = original;
  }
});
