import { test } from 'node:test';
import assert from 'node:assert/strict';
import { outputNodes, lessonFromHash, progressText } from '../render.js';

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

test('lesson IDs come only from well-formed hashes', () => {
  assert.equal(lessonFromHash('#/basics/packages'), 'basics/packages');
  assert.equal(lessonFromHash('#/basics'), '');
  assert.equal(lessonFromHash('#/../etc/passwd'), '');
  assert.equal(lessonFromHash(''), '');
});

test('progress text', () => {
  assert.equal(progressText(3, 10), '3 of 10 lessons done');
});
