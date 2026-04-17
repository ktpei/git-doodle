// git-doodle web editor

let grid = [];       // 7 x numWeeks grid of intensity values (0-4)
let numWeeks = 52;
let intensity = 4;
let tool = 'draw';
let painting = false;
let fontData = null;
let info = null;

// --- Init ---

async function init() {
  info = await fetchJSON('/api/info');
  numWeeks = info.numWeeks;

  document.getElementById('repo-info').textContent =
    `${info.repoName} | ${info.year}`;

  // Load grid from server.
  const gridData = await fetchJSON('/api/grid');
  grid = gridData.cells;

  // Load font.
  fontData = await fetchJSON('/api/font');

  // Populate pattern dropdown.
  const patternSelect = document.getElementById('pattern-select');
  for (const name of info.patterns) {
    const opt = document.createElement('option');
    opt.value = name;
    opt.textContent = name;
    patternSelect.appendChild(opt);
  }

  renderGrid();
  updateStatus();
  setupEventListeners();
}

// --- Grid Rendering ---

function renderGrid() {
  const gridEl = document.getElementById('grid');
  gridEl.innerHTML = '';
  gridEl.style.gridTemplateColumns = `repeat(${numWeeks}, 14px)`;

  for (let col = 0; col < numWeeks; col++) {
    for (let row = 0; row < 7; row++) {
      const cell = document.createElement('div');
      cell.className = 'cell';
      cell.dataset.row = row;
      cell.dataset.col = col;
      cell.dataset.level = grid[row][col];
      gridEl.appendChild(cell);
    }
  }
}

function updateCell(row, col) {
  const cell = document.querySelector(`.cell[data-row="${row}"][data-col="${col}"]`);
  if (cell) {
    cell.dataset.level = grid[row][col];
  }
}

function updateStatus() {
  let activeCells = 0;
  let totalCommits = 0;
  for (let r = 0; r < 7; r++) {
    for (let c = 0; c < numWeeks; c++) {
      if (grid[r][c] > 0) {
        activeCells++;
        const v = grid[r][c];
        totalCommits += [0, 1, 3, 6, 10][v] || v;
      }
    }
  }
  document.getElementById('status-cells').textContent = `${activeCells} cells`;
  document.getElementById('status-commits').textContent = `~${totalCommits} commits`;
}

// --- Event Listeners ---

function setupEventListeners() {
  const gridEl = document.getElementById('grid');

  gridEl.addEventListener('mousedown', (e) => {
    const cell = e.target.closest('.cell');
    if (!cell) return;
    painting = true;
    const row = parseInt(cell.dataset.row);
    const col = parseInt(cell.dataset.col);
    toggleCell(row, col);
  });

  gridEl.addEventListener('mousemove', (e) => {
    if (!painting) return;
    const cell = e.target.closest('.cell');
    if (!cell) return;
    const row = parseInt(cell.dataset.row);
    const col = parseInt(cell.dataset.col);
    grid[row][col] = intensity;
    updateCell(row, col);
    updateStatus();
  });

  document.addEventListener('mouseup', () => { painting = false; });

  // Tool buttons.
  document.querySelectorAll('.tool').forEach(btn => {
    btn.addEventListener('click', () => {
      document.querySelectorAll('.tool').forEach(b => b.classList.remove('active'));
      btn.classList.add('active');
      tool = btn.dataset.tool;

      document.getElementById('text-controls').style.display = tool === 'text' ? 'flex' : 'none';
      document.getElementById('fill-controls').style.display = tool === 'fill' ? 'flex' : 'none';
      document.getElementById('pattern-controls').style.display = tool === 'pattern' ? 'flex' : 'none';
    });
  });

  // Intensity buttons.
  document.querySelectorAll('.intensity').forEach(btn => {
    btn.addEventListener('click', () => {
      document.querySelectorAll('.intensity').forEach(b => b.classList.remove('active'));
      btn.classList.add('active');
      intensity = parseInt(btn.dataset.level);
    });
  });

  // Text input — live preview.
  document.getElementById('text-input').addEventListener('input', renderTextPreview);
  document.getElementById('scale-slider').addEventListener('input', renderTextPreview);

  // Fill.
  document.getElementById('apply-fill').addEventListener('click', applyFill);

  // Pattern.
  document.getElementById('apply-pattern').addEventListener('click', applyPattern);

  // Action buttons.
  document.getElementById('btn-clear').addEventListener('click', clearGrid);
  document.getElementById('btn-wipe').addEventListener('click', wipeRepo);
  document.getElementById('btn-commit').addEventListener('click', commitAndPush);
}

function toggleCell(row, col) {
  if (grid[row][col] === 0) {
    grid[row][col] = intensity;
  } else {
    grid[row][col] = 0;
  }
  updateCell(row, col);
  updateStatus();
}

// --- Text Tool ---

function renderTextPreview() {
  if (!fontData) return;
  const text = document.getElementById('text-input').value.toUpperCase();
  const scale = parseInt(document.getElementById('scale-slider').value);

  // Clear overlay highlights.
  document.querySelectorAll('.cell.overlay').forEach(c => c.classList.remove('overlay'));

  if (!text) return;

  // Render text onto a temporary buffer.
  let col = 1; // start offset
  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    const glyph = fontData[ch];
    if (!glyph) continue;

    for (let r = 0; r < 7; r++) {
      for (let px = 0; px < 5; px++) {
        if (glyph[r][px]) {
          for (let s = 0; s < scale; s++) {
            const c = col + px * scale + s;
            if (c < numWeeks) {
              const cellEl = document.querySelector(`.cell[data-row="${r}"][data-col="${c}"]`);
              if (cellEl) cellEl.classList.add('overlay');
            }
          }
        }
      }
    }

    const charWidth = (ch === ' ' ? 3 : 5) * scale;
    col += charWidth + scale;
  }
}

// --- Fill ---

async function applyFill() {
  const profile = document.getElementById('fill-profile').value;
  // Generate fill client-side using simple random.
  const profiles = {
    realistic: { density: 0.55, min: 1, max: 3, wdWeight: 1.2, weWeight: 0.3 },
    hardcore:  { density: 0.95, min: 3, max: 4, wdWeight: 1.0, weWeight: 1.0 },
    casual:    { density: 0.18, min: 1, max: 1, wdWeight: 1.3, weWeight: 0.2 },
    weekend:   { density: 0.45, min: 2, max: 3, wdWeight: 0.15, weWeight: 1.5 },
  };

  const p = profiles[profile];
  if (!p) return;

  for (let col = 0; col < numWeeks; col++) {
    for (let row = 0; row < 7; row++) {
      let d = p.density;
      if (row === 0 || row === 6) d *= p.weWeight;
      else d *= p.wdWeight;
      d = Math.min(1, Math.max(0, d));

      if (Math.random() < d) {
        const range = p.max - p.min + 1;
        grid[row][col] = p.min + Math.floor(Math.random() * range);
      }
    }
  }

  renderGrid();
  updateStatus();
  syncGrid();
}

// --- Pattern ---

async function applyPattern() {
  const name = document.getElementById('pattern-select').value;
  const patternData = await fetchJSON(`/api/patterns/${name}`);

  // Stamp pattern at col 1, row 0.
  for (let r = 0; r < patternData.rows; r++) {
    for (let c = 0; c < patternData.cols; c++) {
      const v = patternData.cells[r][c];
      if (v > 0 && (1 + c) < numWeeks) {
        grid[r][1 + c] = v;
      }
    }
  }

  renderGrid();
  updateStatus();
  syncGrid();
}

// --- Actions ---

function clearGrid() {
  for (let r = 0; r < 7; r++) {
    for (let c = 0; c < numWeeks; c++) {
      grid[r][c] = 0;
    }
  }
  renderGrid();
  updateStatus();
  syncGrid();
}

async function wipeRepo() {
  if (!confirm('This will delete ALL commits and force push. Are you sure?')) return;

  const btn = document.getElementById('btn-wipe');
  btn.textContent = 'Wiping...';
  btn.disabled = true;

  try {
    const res = await fetch('/api/wipe', { method: 'POST' });
    if (!res.ok) throw new Error(await res.text());
    clearGrid();
    alert('Wiped! All commits removed.');
  } catch (e) {
    alert('Wipe failed: ' + e.message);
  } finally {
    btn.textContent = 'Wipe Repo';
    btn.disabled = false;
  }
}

async function commitAndPush() {
  // First sync the grid.
  await syncGrid();

  const btn = document.getElementById('btn-commit');
  btn.textContent = 'Committing...';
  btn.disabled = true;

  try {
    const res = await fetch('/api/commit', { method: 'POST' });
    if (!res.ok) throw new Error(await res.text());
    const result = await res.json();
    alert(`Done! ${result.commits} commits pushed.`);
  } catch (e) {
    alert('Commit failed: ' + e.message);
  } finally {
    btn.textContent = 'Commit & Push';
    btn.disabled = false;
  }
}

// --- Helpers ---

async function syncGrid() {
  await fetch('/api/grid', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ rows: 7, cols: numWeeks, cells: grid }),
  });
}

async function fetchJSON(url) {
  const res = await fetch(url);
  return res.json();
}

// Start.
init();
