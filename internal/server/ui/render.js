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

export function progressText(done, total) {
  return `${done} of ${total} lessons done`;
}
