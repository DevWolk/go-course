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

// startLesson returns the lesson to open when the address names none: the one
// the learner had open last, unless the course no longer has it, or the first.
export function startLesson(chapters, last) {
  const known = chapters.some((chapter) => chapter.lessons.some((l) => l.id === last));
  return known ? last : chapters[0].lessons[0].id;
}

// runSummary describes the result of Run or Check. A program that ends with
// status 0 did what it should, and so did an example that fails to build or
// ends with the exit status its lesson declares, such as a panic it shows on
// purpose: the learner may run it as it is or after fixing it.
export function runSummary(result, test, lesson) {
  const seconds = result.millis < 1000 ? `${result.millis} ms` : `${(result.millis / 1000).toFixed(1)} s`;
  if (result.timedOut) return { text: 'Stopped: the program ran too long.', pass: false };
  if (test) {
    return result.passed
      ? { text: `All tests passed in ${seconds}.`, pass: true }
      : { text: 'Some tests failed or the code does not build.', pass: false };
  }
  if (result.buildFailed) {
    return lesson?.kind === 'example' && lesson.expect === 'build-error'
      ? { text: 'The code does not build, as this lesson expects.', pass: true }
      : { text: 'The code does not build.', pass: false };
  }
  if (result.exitCode === 0) return { text: `Finished in ${seconds}.`, pass: true };
  if (lesson?.kind === 'example' && lesson.exitCode && result.exitCode === lesson.exitCode) {
    return { text: `Exited with status ${result.exitCode}, as this lesson expects.`, pass: true };
  }
  return { text: `Exited with status ${result.exitCode}.`, pass: false };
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
