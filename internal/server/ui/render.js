// Pure helpers for the course page, tested with node --test.

const imagePrefix = 'IMAGE:';

// outputNodes turns program output into DOM nodes: text runs, and an <img>
// for each line the Tour's pic package prints as "IMAGE:<base64 PNG>".
export function outputNodes(output, doc) {
  const nodes = [];
  let text = '';
  const flush = () => {
    if (!text) return;
    const pre = doc.createElement('pre');
    pre.textContent = text;
    nodes.push(pre);
    text = '';
  };
  for (const line of (output || '').split(/(?<=\n)/)) {
    const trimmed = line.trimEnd();
    if (trimmed.startsWith(imagePrefix) && /^[A-Za-z0-9+/=]+$/.test(trimmed.slice(imagePrefix.length))) {
      flush();
      const img = doc.createElement('img');
      img.src = `data:image/png;base64,${trimmed.slice(imagePrefix.length)}`;
      img.alt = 'Image drawn by the program';
      nodes.push(img);
    } else {
      text += line;
    }
  }
  flush();
  return nodes;
}

// lessonFromHash returns the lesson ID in "#/chapter/lesson", or "".
export function lessonFromHash(hash) {
  const match = /^#\/([a-z0-9-]+\/[a-z0-9-]+)$/.exec(hash || '');
  return match ? match[1] : '';
}

// chapterProgress counts the lessons of one chapter and those done.
export function chapterProgress(chapter, progress) {
  const done = chapter.lessons.filter((l) => progress[l.id]?.done).length;
  return { done, total: chapter.lessons.length };
}

// courseProgress counts the course and its practice problems separately:
// a bank of problems would otherwise swamp the count of lessons.
export function courseProgress(chapters, progress) {
  const sum = { course: { done: 0, total: 0 }, practice: { done: 0, total: 0 } };
  for (const chapter of chapters) {
    const { done, total } = chapterProgress(chapter, progress);
    const into = chapter.practice ? sum.practice : sum.course;
    into.done += done;
    into.total += total;
  }
  return sum;
}

export function progressText({ course, practice }) {
  const lessons = `${course.done} of ${course.total} lessons done`;
  if (practice.total === 0) return lessons;
  return `${lessons}, ${practice.done} of ${practice.total} practice problems solved`;
}

// playgroundText packs a lesson as the Go Playground's multi-file format
// (txtar): main.go first without a header, then go.mod and the other files.
// Tests stay out so the Playground runs main. goMod is the lessons' go.mod.
export function playgroundText(files, goMod) {
  const code = files.filter((f) => !f.name.endsWith('_test.go') && !f.name.startsWith('solution/'));
  const main = code.find((f) => f.name === 'main.go');
  const rest = code.filter((f) => f !== main);
  const section = (name, content) => `-- ${name} --\n${content.endsWith('\n') ? content : `${content}\n`}`;
  return [
    main ? (main.content.endsWith('\n') ? main.content : `${main.content}\n`) : '',
    section('go.mod', goMod),
    ...rest.map((f) => section(f.name, f.content)),
  ].join('\n');
}
