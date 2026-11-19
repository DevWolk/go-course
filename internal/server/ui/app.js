// The course page: a table of contents, one lesson at a time, an editor for
// the lesson's files and the output of Run and Check.
import { outputNodes, lessonFromHash, progressText, playgroundText, chapterProgress, courseProgress } from './render.js';

const token = document.querySelector('meta[name="course-token"]').content;
const $ = (id) => document.getElementById(id);

const state = {
  course: null,
  lesson: null,
  docs: new Map(), // file name -> {doc, editable}
  current: '',
  pending: new Map(), // file name -> timeout id
  busy: false,
  openChapters: new Set(), // chapter slugs the learner expanded in the contents
};

async function api(path, options = {}) {
  const response = await fetch(path, {
    ...options,
    headers: { 'X-Course-Token': token, ...(options.headers || {}) },
  });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(body.error || `${response.status} ${response.statusText}`);
  }
  return body;
}

const lessonPath = (id) => `/api/lessons/${id}`;

// ---- Contents ----

// Each chapter is a <details>: the chapter of the open lesson is expanded,
// and chapters the learner expanded stay so across re-renders.
function renderContents() {
  const { course } = state;
  const list = $('toc-list');
  const nodes = [];
  let part = null;
  for (const chapter of course.chapters) {
    if (chapter.part && chapter.part !== part) {
      part = chapter.part;
      const h = document.createElement('h3');
      h.className = 'Toc-part';
      h.textContent = part;
      nodes.push(h);
    }
    const details = document.createElement('details');
    details.className = 'Toc-chapter';
    details.dataset.slug = chapter.slug;
    details.open = chapter.slug === state.lesson?.chapter || state.openChapters.has(chapter.slug);
    const summary = document.createElement('summary');
    const title = document.createElement('span');
    title.textContent = chapter.title;
    const count = document.createElement('span');
    const { done, total } = chapterProgress(chapter, course.progress);
    count.className = 'Toc-count';
    count.textContent = `${done} of ${total}`;
    if (done === total) count.dataset.done = '';
    // The space keeps the title and the count apart in the accessible name;
    // flex layout does not render it.
    summary.append(title, ' ', count);
    const ol = document.createElement('ol');
    for (const lesson of chapter.lessons) {
      const li = document.createElement('li');
      const a = document.createElement('a');
      a.href = `#/${lesson.id}`;
      a.textContent = lesson.title;
      a.dataset.id = lesson.id;
      if (course.progress[lesson.id]?.done) a.dataset.done = '';
      if (state.lesson?.id === lesson.id) a.setAttribute('aria-current', 'page');
      li.append(a);
      ol.append(li);
    }
    details.append(summary, ol);
    nodes.push(details);
  }
  list.replaceChildren(...nodes);
  $('progress').textContent = progressText(courseProgress(course.chapters, course.progress));
}

function openContents() {
  const toc = $('toc');
  toc.showModal();
  $('toc-open').setAttribute('aria-expanded', 'true');
  toc.querySelector('[aria-current="page"]')?.scrollIntoView({ block: 'center' });
}

function setupContents() {
  const toc = $('toc');
  $('toc-open').addEventListener('click', openContents);
  $('toc-close').addEventListener('click', () => toc.close());
  toc.addEventListener('close', () => $('toc-open').setAttribute('aria-expanded', 'false'));
  // closedby="any" handles clicks outside where supported; this covers the rest.
  toc.addEventListener('click', (event) => {
    if (event.target === toc) toc.close();
  });
  $('toc-list').addEventListener('click', (event) => {
    if (event.target.closest('a')) toc.close();
  });
  // toggle does not bubble, hence capture.
  $('toc-list').addEventListener('toggle', (event) => {
    const slug = event.target.dataset?.slug;
    if (!slug) return;
    if (event.target.open) state.openChapters.add(slug);
    else state.openChapters.delete(slug);
  }, { capture: true });
}

// ---- Confirmation ----

function confirmAction(title, text, ok) {
  const dialog = $('confirm');
  $('confirm-title').textContent = title;
  $('confirm-text').textContent = text;
  $('confirm-ok').textContent = ok;
  dialog.returnValue = '';
  dialog.showModal();
  return new Promise((resolve) => {
    dialog.addEventListener('close', () => resolve(dialog.returnValue === 'ok'), { once: true });
  });
}

// ---- Editor ----

let editor = null;

function createEditor() {
  editor = window.CodeMirror($('editor'), {
    mode: 'text/x-go',
    lineNumbers: true,
    indentUnit: 4,
    tabSize: 4,
    indentWithTabs: true,
    matchBrackets: true,
    autoCloseBrackets: true,
    screenReaderLabel: 'Code editor',
    extraKeys: {
      'Ctrl-Enter': () => run(false),
      'Cmd-Enter': () => run(false),
      'Shift-Ctrl-Enter': () => run(true),
      'Shift-Cmd-Enter': () => run(true),
      'Ctrl-/': 'toggleComment',
      'Cmd-/': 'toggleComment',
      Tab: (cm) => (cm.somethingSelected() ? cm.indentSelection('add') : cm.replaceSelection('\t')),
    },
  });
}

function showFile(name) {
  const entry = state.docs.get(name);
  if (!entry) return;
  state.current = name;
  editor.swapDoc(entry.doc);
  editor.setOption('readOnly', entry.editable ? false : 'nocursor');
  for (const tab of $('tabs').children) {
    const selected = tab.dataset.name === name;
    tab.setAttribute('aria-selected', String(selected));
    tab.tabIndex = selected ? 0 : -1;
  }
  $('format').disabled = !entry.editable;
  editor.refresh();
}

function addTab(name, label, editable) {
  const tab = document.createElement('button');
  tab.type = 'button';
  tab.setAttribute('role', 'tab');
  tab.className = 'Tab';
  tab.dataset.name = name;
  tab.textContent = editable ? label : `${label} (read-only)`;
  tab.setAttribute('aria-controls', 'editor');
  tab.addEventListener('click', () => showFile(name));
  $('tabs').append(tab);
}

function loadFiles(files) {
  state.docs.clear();
  $('tabs').replaceChildren();
  for (const file of files) {
    const doc = window.CodeMirror.Doc(file.content, 'text/x-go');
    if (file.editable) doc.on('change', () => scheduleSave(file.name));
    state.docs.set(file.name, { doc, editable: file.editable });
    addTab(file.name, file.name, file.editable);
  }
  showFile(files[0]?.name);
}

function scheduleSave(name) {
  clearTimeout(state.pending.get(name));
  $('save-state').textContent = 'Unsaved';
  state.pending.set(name, setTimeout(() => save(name), 600));
}

async function save(name) {
  clearTimeout(state.pending.get(name));
  state.pending.delete(name);
  const entry = state.docs.get(name);
  const lesson = state.lesson;
  try {
    await api(`${lessonPath(lesson.id)}/files/${encodeURIComponent(name)}`, {
      method: 'PUT',
      body: entry.doc.getValue(),
    });
    if (state.pending.size === 0) $('save-state').textContent = 'Saved';
  } catch (err) {
    $('save-state').textContent = `Not saved: ${err.message}`;
    throw err;
  }
}

async function flushSaves() {
  await Promise.all([...state.pending.keys()].map(save));
}

// ---- Run and check ----

async function run(test) {
  const lesson = state.lesson;
  if (!lesson || state.busy || (test && lesson.kind !== 'exercise')) return;
  state.busy = true;
  setBusy(true);
  $('summary').textContent = test ? 'Checking…' : 'Running…';
  $('output').replaceChildren();
  $('tests').replaceChildren();
  try {
    await flushSaves();
    const result = await api(`${lessonPath(lesson.id)}/${test ? 'check' : 'run'}`, { method: 'POST' });
    if (state.lesson !== lesson) return;
    showResult(result, test);
    if (result.done) markDone(lesson.id);
  } catch (err) {
    $('summary').textContent = err.message;
  } finally {
    state.busy = false;
    setBusy(false);
  }
}

function setBusy(busy) {
  for (const id of ['run', 'check', 'reset', 'solution']) $(id).disabled = busy;
  if (!busy) updateButtons();
}

function showResult(result, test) {
  const seconds = result.millis < 1000 ? `${result.millis} ms` : `${(result.millis / 1000).toFixed(1)} s`;
  let summary;
  if (result.timedOut) summary = 'Stopped: the program ran too long.';
  else if (test) summary = result.passed ? `All tests passed in ${seconds}.` : 'Some tests failed or the code does not build.';
  else summary = result.exitCode === 0 ? `Finished in ${seconds}.` : `Exited with status ${result.exitCode}.`;
  if (result.truncated) summary += ' Output was cut.';
  $('summary').textContent = summary;
  $('summary').dataset.state = result.passed ? 'pass' : 'fail';

  const tests = (result.tests || []).map((t) => {
    const li = document.createElement('li');
    li.dataset.state = t.passed ? 'pass' : t.skipped ? 'skip' : 'fail';
    const name = document.createElement('span');
    name.textContent = `${t.passed ? 'PASS' : t.skipped ? 'SKIP' : 'FAIL'}  ${t.name}`;
    li.append(name);
    if (!t.passed && t.output) {
      const pre = document.createElement('pre');
      pre.textContent = t.output;
      li.append(pre);
    }
    return li;
  });
  $('tests').replaceChildren(...tests);
  $('output').replaceChildren(...outputNodes(result.output, document));
}

function markDone(id) {
  state.course.progress[id] = { done: true };
  if (state.lesson?.id === id) state.lesson.done = true;
  renderContents();
  updateButtons();
}

// ---- Lesson ----

function linkList(title, links) {
  if (!links?.length) return null;
  const section = document.createElement('section');
  section.className = 'Links';
  const h = document.createElement('h2');
  h.textContent = title;
  const ul = document.createElement('ul');
  for (const link of links) {
    const li = document.createElement('li');
    const a = document.createElement('a');
    a.href = link.url;
    a.textContent = link.title;
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
    li.append(a);
    if (link.note) li.append(` — ${link.note}`);
    if (link.license) {
      const small = document.createElement('small');
      small.textContent = ` (${link.license})`;
      li.append(small);
    }
    ul.append(li);
  }
  section.append(h, ul);
  return section;
}

function pagerLink(el, ref, label) {
  el.hidden = !ref;
  if (!ref) return;
  el.href = `#/${ref.id}`;
  el.textContent = `${label} ${ref.title}`;
}

function updateButtons() {
  const lesson = state.lesson;
  if (!lesson) return;
  $('check').hidden = lesson.kind !== 'exercise';
  $('solution').hidden = !lesson.hasSolution;
  $('read-row').hidden = lesson.kind !== 'text' || lesson.done;
}

async function showLesson(id) {
  await flushSaves().catch(() => {});
  let lesson;
  try {
    lesson = await api(lessonPath(id));
  } catch (err) {
    $('lesson-title').textContent = 'Lesson not found';
    $('lesson-body').textContent = err.message;
    return;
  }
  state.lesson = lesson;
  try { localStorage.setItem('gocourse:last', id); } catch { /* storage unavailable */ }

  const chapter = state.course.chapters.find((c) => c.slug === lesson.chapter);
  $('lesson-chapter').textContent = chapter?.title || '';
  $('lesson-title').textContent = lesson.title;
  document.title = `${lesson.title} · ${state.course.title}`;
  $('lesson-body').innerHTML = lesson.html; // the course's own Markdown, raw HTML disabled
  for (const a of $('lesson-body').querySelectorAll('a[href^="http"]')) {
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
  }
  const links = [
    linkList('In real code', lesson.realCode),
    linkList('Further reading', lesson.references),
    linkList('Sources', lesson.sources),
  ].filter(Boolean);
  $('lesson-links').replaceChildren(...links);
  pagerLink($('prev'), lesson.prev, '←');
  pagerLink($('next'), lesson.next, '→');

  const hasCode = lesson.files?.length > 0;
  $('work').hidden = !hasCode;
  $('lesson').classList.toggle('Lesson-text', !hasCode);
  $('summary').textContent = '';
  $('output').replaceChildren();
  $('tests').replaceChildren();
  $('save-state').textContent = '';
  $('workdir').textContent = hasCode ? `Your files: ${lesson.dir}` : '';
  if (hasCode) loadFiles(lesson.files);
  updateButtons();
  renderContents();
  $('lesson').hidden = false;
  $('loading').hidden = true;
  $('lesson-title').focus({ preventScroll: true });
  window.scrollTo(0, 0);
}

function route() {
  const id = lessonFromHash(location.hash);
  if (id) {
    showLesson(id);
    return;
  }
  let last = null;
  try { last = localStorage.getItem('gocourse:last'); } catch { /* storage unavailable */ }
  const first = state.course.chapters[0].lessons[0].id;
  location.replace(`#/${last || first}`);
}

// ---- Actions ----

function setupActions() {
  $('run').addEventListener('click', () => run(false));
  $('check').addEventListener('click', () => run(true));

  $('format').addEventListener('click', async () => {
    const entry = state.docs.get(state.current);
    if (!entry?.editable) return;
    try {
      const { content } = await api('/api/format', { method: 'POST', body: entry.doc.getValue() });
      const cursor = entry.doc.getCursor();
      entry.doc.setValue(content);
      entry.doc.setCursor(cursor);
    } catch (err) {
      $('summary').textContent = `Format: ${err.message}`;
    }
  });

  $('reset').addEventListener('click', async () => {
    const lesson = state.lesson;
    if (!await confirmAction('Reset this lesson?', 'Your changes to the editable files are replaced with the starting code.', 'Reset')) return;
    for (const name of state.pending.keys()) clearTimeout(state.pending.get(name));
    state.pending.clear();
    loadFiles(await api(`${lessonPath(lesson.id)}/reset`, { method: 'POST' }));
    $('save-state').textContent = 'Reset';
  });

  $('solution').addEventListener('click', async () => {
    const lesson = state.lesson;
    if (!await confirmAction('Show the solution?', 'It opens in read-only tabs next to your code. Your files stay as they are.', 'Show')) return;
    const files = await api(`${lessonPath(lesson.id)}/solution`);
    for (const file of files) {
      const name = `solution/${file.name}`;
      if (!state.docs.has(name)) {
        state.docs.set(name, { doc: window.CodeMirror.Doc(file.content, 'text/x-go'), editable: false });
        addTab(name, name, false);
      }
    }
    showFile(`solution/${files[0].name}`);
  });

  $('playground').addEventListener('click', async () => {
    const ok = await confirmAction(
      'Open in the Go Playground?',
      'Your code is copied to the clipboard and the Go Playground opens in a new tab. Paste it there and press Run. The Playground runs code on go.dev, not on this computer.',
      'Copy and open',
    );
    if (!ok) return;
    const files = [...state.docs.entries()].map(([name, entry]) => ({ name, content: entry.doc.getValue() }));
    try {
      await navigator.clipboard.writeText(playgroundText(files, state.course.goMod));
      window.open('https://go.dev/play/', '_blank', 'noopener');
      $('summary').textContent = 'Copied. Paste the code into the Playground tab.';
    } catch (err) {
      $('summary').textContent = `Could not copy the code: ${err.message}`;
    }
  });

  $('mark-read').addEventListener('click', async () => {
    const lesson = state.lesson;
    await api(`${lessonPath(lesson.id)}/done`, { method: 'POST' });
    markDone(lesson.id);
  });

  $('tabs').addEventListener('keydown', (event) => {
    const tabs = [...$('tabs').children];
    const i = tabs.indexOf(document.activeElement);
    if (i < 0) return;
    const step = { ArrowRight: 1, ArrowLeft: -1 }[event.key];
    if (!step) return;
    event.preventDefault();
    const next = tabs[(i + step + tabs.length) % tabs.length];
    next.focus();
    showFile(next.dataset.name);
  });

  document.addEventListener('keydown', (event) => {
    if (event.target.closest?.('.CodeMirror, input, textarea, dialog')) return;
    if (event.key === 'PageDown' && state.lesson?.next) location.hash = `#/${state.lesson.next.id}`;
    if (event.key === 'PageUp' && state.lesson?.prev) location.hash = `#/${state.lesson.prev.id}`;
  });

  window.addEventListener('pagehide', () => { flushSaves().catch(() => {}); });
}

async function start() {
  try {
    state.course = await api('/api/course');
  } catch (err) {
    $('loading').textContent = `The course could not load: ${err.message}`;
    return;
  }
  $('lesson-title').tabIndex = -1;
  createEditor();
  setupContents();
  setupActions();
  renderContents();
  window.addEventListener('hashchange', route);
  route();
}

start();
