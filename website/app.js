{
  // What each harness does with each type, as declared by its adapter.
  const file = (dir, ext = '.md') => id => `${dir}/${id}${ext}`;
  const into = path => () => path;
  const HARNESSES = [
    { name: 'opencode', color: '#ffd75f', on: true, to: { skill: id => `.opencode/skills/${id}/SKILL.md`, agent: file('.opencode/agents'), command: file('.opencode/commands'), rule: into('listed under "instructions" in the OpenCode config') } },
    { name: 'claude', color: '#ff875f', on: true, to: { skill: id => `.claude/skills/${id}/SKILL.md`, agent: file('.claude/agents'), command: file('.claude/commands'), rule: into('CLAUDE.md') } },
    { name: 'codex', color: '#87d7af', on: true, to: { skill: into('AGENTS.md'), rule: into('AGENTS.md') } },
    { name: 'cursor', color: '#87afff', on: true, part: ['skill'], to: { skill: id => `.cursor/skills/${id}/SKILL.md`, rule: file('.cursor/rules', '.mdc') } },
    { name: 'gemini', color: '#ff87d7', on: false, to: { skill: into('GEMINI.md'), agent: into('GEMINI.md'), command: into('GEMINI.md'), rule: into('GEMINI.md') } },
  ];
  const TYPES = ['skill', 'agent', 'command', 'rule'];
  const $ = id => document.getElementById(id);
  const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;

  // The logo is inlined so its beams can be animated.
  if (!calm) fetch('images/logo.svg').then(r => r.ok ? r.text() : '').then(svg => { if (svg.startsWith('<svg')) $('logo').innerHTML = svg; }).catch(() => {});

  const box = (group, name, on, color) => `<label><input type="checkbox" id="${group}-${name}" name="${group}" value="${name}"${on ? ' checked' : ''}${color ? ` style="--c:${color}"` : ''}>${name}</label>`;
  const group = (title, rows) => `<fieldset><legend>${title}</legend>${rows.join('')}</fieldset>`;
  $('choices').innerHTML =
    group('Harnesses', HARNESSES.map(h => box('harness', h.name, h.on, h.color))) +
    group('Languages', ['go', 'rust', 'python', 'typescript'].map(n => box('languages', n, n === 'go'))) +
    group('Strategies', ['tdd', 'spec-driven', 'docs-first'].map(n => box('strategies', n, n === 'tdd'))) +
    group('Baseline', [box('baseline', 'baseline', true)]);

  let focus = 'golang-testing', order = [];
  const chosen = name => [...document.querySelectorAll(`#choices input[name=${name}]:checked`)].map(i => i.value);
  const plural = (n, word) => `${n} ${word}${n === 1 ? '' : word.endsWith('s') ? 'es' : 's'}`;

  function draw(still) {
    const ids = new Set(chosen('baseline').length ? CATALOG.baseline : []);
    for (const g of ['languages', 'strategies']) for (const n of chosen(g)) CATALOG[g][n].forEach(id => ids.add(id));
    const sets = TYPES.map(type => ({ type, ids: [...ids].filter(id => CATALOG.types[id] === type).sort() })).filter(s => s.ids.length);
    order = sets.flatMap(s => s.ids);
    if (!order.includes(focus)) focus = order[0];
    const tools = HARNESSES.filter(h => chosen('harness').includes(h.name));
    const type = CATALOG.types[focus];

    const cells = state => {
      let i = 0;
      return `<div class="cells">${sets.map(s => `<div class="${state(s.type)}" style="--n:${s.ids.length}">${s.ids.map(id => `<span class="cell${id === focus ? ' on' : ''}" data-id="${id}" title="${id}" style="--i:${i++}"></span>`).join('')}</div>`).join('')}</div>`;
    };
    const lane = (name, color, count, state, path) => `<div class="lane${color ? '' : ' canon'}"${color ? ` style="--c:${color}"` : ''}><header><span>${name}</span><span>${count}</span></header>${cells(state)}<p class="path">${path}</p></div>`;

    $('count').textContent = `${plural(order.length, 'resource')} for ${plural(tools.length, 'harness')}`;
    const gaps = tools.map(h => {
      const lost = sets.filter(s => !h.to[s.type]);
      const n = lost.reduce((sum, s) => sum + s.ids.length, 0);
      return n ? `${h.name} skips ${n} (${lost.map(s => s.type + 's').join(', ')}).` : '';
    }).filter(Boolean).join(' ');
    $('gaps').textContent = !order.length ? 'Choose a language, a strategy or the baseline.' : !tools.length ? 'Choose at least one harness.' : gaps || 'Every selected harness receives the full set.';

    $('lanes').className = still || calm ? 'still' : '';
    $('lanes').innerHTML = !order.length ? '' :
      `<div class="heads">${sets.map(s => `<span style="--n:${s.ids.length}">${s.type} ${s.ids.length}</span>`).join('')}</div>` +
      lane('canonical', '', order.length, () => 'full', `.agents/${type}s/${focus}/`) +
      tools.map(h => lane(h.name, h.color, sets.reduce((n, s) => n + (h.to[s.type] ? s.ids.length : 0), 0),
        t => !h.to[t] ? 'none' : h.part?.includes(t) ? 'part' : 'full',
        h.to[type] ? h.to[type](focus) + (h.part?.includes(type) ? ' (degraded)' : '') : `no ${type} form, skipped`)).join('');
    $('focus').textContent = order.length ? `${focus}, ${type}` : '';
    $('prev').disabled = $('next').disabled = !order.length;
  }
  const step = by => { focus = order[(order.indexOf(focus) + by + order.length) % order.length]; draw(true); };

  $('choices').addEventListener('change', () => draw(false));
  $('choices').addEventListener('submit', e => e.preventDefault());
  $('lanes').addEventListener('click', e => { const id = e.target.dataset?.id; if (id) { focus = id; draw(true); } });
  $('prev').addEventListener('click', () => step(-1));
  $('next').addEventListener('click', () => step(1));
  draw(false);

  for (const button of document.querySelectorAll('.cmd button')) {
    button.addEventListener('click', async () => {
      const code = button.previousElementSibling;
      try {
        await navigator.clipboard.writeText(code.textContent);
        button.textContent = 'Copied';
      } catch {
        getSelection().selectAllChildren(code);
        button.textContent = 'Selected';
      }
      setTimeout(() => { button.textContent = 'Copy'; }, 1600);
    });
  }
}
