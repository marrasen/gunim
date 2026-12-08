// Draws each <svg class="i" data-i="name"> from icons.js.
for (const el of document.querySelectorAll('svg[data-i]')) {
  el.setAttribute('viewBox', '0 0 24 24');
  const p = document.createElementNS('http://www.w3.org/2000/svg', 'path');
  p.setAttribute('d', ICONS[el.dataset.i] || '');
  el.appendChild(p);
}
