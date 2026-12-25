import { test } from 'node:test';
import assert from 'node:assert/strict';
import { outputNodes, lessonFromHash, progressText, playgroundText, chapterProgress, courseProgress, runSummary, startLesson } from '../render.js';

const doc = {
  createElement(tag) {
    return { tag, textContent: '', src: '', alt: '' };
  },
};

test('plain output becomes one text block', () => {
  const nodes = outputNodes('hello\nworld\n', doc);
  assert.equal(nodes.length, 1);
  assert.equal(nodes[0].tag, 'pre');
  assert.equal(nodes[0].textContent, 'hello\nworld\n');
});

test('IMAGE lines become images between text blocks', () => {
  const nodes = outputNodes('before\nIMAGE:iVBORw0KGgo=\nafter\n', doc);
  assert.deepEqual(nodes.map((n) => n.tag), ['pre', 'img', 'pre']);
  assert.equal(nodes[1].src, 'data:image/png;base64,iVBORw0KGgo=');
  assert.ok(nodes[1].alt);
});

test('an IMAGE line with other characters stays text', () => {
  const nodes = outputNodes('IMAGE:"><script>\n', doc);
  assert.deepEqual(nodes.map((n) => n.tag), ['pre']);
});

test('empty output has no nodes', () => {
  assert.deepEqual(outputNodes('', doc), []);
  assert.deepEqual(outputNodes(undefined, doc), []);
});

test('the course opens at the last lesson only while the course has it', () => {
  const chapters = [{ lessons: [{ id: 'a/one' }] }, { lessons: [{ id: 'b/two' }] }];
  assert.equal(startLesson(chapters, 'b/two'), 'b/two');
  assert.equal(startLesson(chapters, 'moved/two'), 'a/one');
  assert.equal(startLesson(chapters, null), 'a/one');
});

test('lesson IDs come only from well-formed hashes', () => {
  assert.equal(lessonFromHash('#/basics/packages'), 'basics/packages');
  assert.equal(lessonFromHash('#/basics'), '');
  assert.equal(lessonFromHash('#/../etc/passwd'), '');
  assert.equal(lessonFromHash(''), '');
});

const chapters = [
  { slug: 'basics', lessons: [{ id: 'basics/a' }, { id: 'basics/b' }] },
  { slug: 'errors', lessons: [{ id: 'errors/a' }] },
  { slug: 'easy', practice: true, lessons: [{ id: 'easy/a' }, { id: 'easy/b' }, { id: 'easy/c' }] },
];
const progress = { 'basics/b': { done: true }, 'easy/c': { done: true }, 'easy/a': { done: false }, 'gone/x': { done: true } };

test('chapter progress counts only that chapter', () => {
  assert.deepEqual(chapterProgress(chapters[0], progress), { done: 1, total: 2 });
  assert.deepEqual(chapterProgress(chapters[1], progress), { done: 0, total: 1 });
});

test('course progress keeps practice problems apart and ignores unknown lessons', () => {
  assert.deepEqual(courseProgress(chapters, progress), {
    course: { done: 1, total: 3 },
    practice: { done: 1, total: 3 },
  });
});

test('progress text names practice problems only when there are some', () => {
  assert.equal(progressText(courseProgress(chapters, progress)), '1 of 3 lessons done, 1 of 3 practice problems solved');
  assert.equal(progressText(courseProgress(chapters.slice(0, 2), progress)), '1 of 3 lessons done');
});

test('playground text puts main.go first and leaves tests and solutions out', () => {
  const text = playgroundText([
    { name: 'main.go', content: 'package main\n\nfunc main() {}' },
    { name: 'main_test.go', content: 'package main' },
    { name: 'pic/pic.go', content: 'package pic\n' },
    { name: 'solution/main.go', content: 'package main // answer\n' },
  ], 'module lesson\n\ngo 1.25\n');
  assert.equal(text, 'package main\n\nfunc main() {}\n\n-- go.mod --\nmodule lesson\n\ngo 1.25\n\n-- pic/pic.go --\npackage pic\n');
});

test('run summary tells a failed build from a program that exits non-zero', () => {
  const example = { kind: 'example' };
  assert.deepEqual(runSummary({ millis: 40, exitCode: 0 }, false, example), { text: 'Finished in 40 ms.', pass: true });
  assert.deepEqual(runSummary({ millis: 40, exitCode: 1, buildFailed: true }, false, example), { text: 'The code does not build.', pass: false });
  assert.deepEqual(runSummary({ millis: 40, exitCode: 2 }, false, example), { text: 'Exited with status 2.', pass: false });
  assert.deepEqual(runSummary({ millis: 40, exitCode: -1, timedOut: true }, false, example), { text: 'Stopped: the program ran too long.', pass: false });
});

test('run summary accepts the exit status an example declares', () => {
  const panics = { kind: 'example', exitCode: 2 };
  assert.deepEqual(runSummary({ millis: 40, exitCode: 2 }, false, panics), { text: 'Exited with status 2, as this lesson expects.', pass: true });
  // Fixed, the example ends cleanly, which is a success too.
  assert.deepEqual(runSummary({ millis: 40, exitCode: 0 }, false, panics), { text: 'Finished in 40 ms.', pass: true });
  assert.deepEqual(runSummary({ millis: 40, exitCode: 1 }, false, panics), { text: 'Exited with status 1.', pass: false });
  const brokenOnPurpose = { kind: 'example', expect: 'build-error' };
  assert.deepEqual(runSummary({ millis: 40, exitCode: 1, buildFailed: true }, false, brokenOnPurpose), { text: 'The code does not build, as this lesson expects.', pass: true });
  // An exercise's declared status describes the bug to fix, not a success.
  assert.deepEqual(runSummary({ millis: 40, exitCode: 2 }, false, { kind: 'exercise', exitCode: 2 }), { text: 'Exited with status 2.', pass: false });
});

test('check summary', () => {
  assert.deepEqual(runSummary({ millis: 1500, passed: true }, true, { kind: 'exercise' }), { text: 'All tests passed in 1.5 s.', pass: true });
  assert.deepEqual(runSummary({ millis: 1500, passed: false }, true, { kind: 'exercise' }), { text: 'Some tests failed or the code does not build.', pass: false });
});
