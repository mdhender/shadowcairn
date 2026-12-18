#!/usr/bin/env node
// screenshot captures a page of the running app, or one element on it, as a PNG.
// It starts headless Chrome, signs in through the dev route (APP_ENV=local only)
// when --as is given, waits for the page and its fonts, and prints a JSON result.
//
// Usage:
//   node tools/screenshot/screenshot.mjs --path /reports --out .amp/in/artifacts/reports.png
//   node tools/screenshot/screenshot.mjs --as wraith@example.com \
//     --path '/games/10/positions/5/report?lang=de' --selector 'article:has(h3)' --index 1 \
//     --out .amp/in/artifacts/gwynna-de.png
//
// Options:
//   --path PATH        page to open, relative to --base (required)
//   --out FILE         PNG to write (required)
//   --base URL         app URL (default http://localhost:8000)
//   --as EMAIL         sign in as this user through /__dev/log-me-in first
//   --selector CSS     capture the first element matching CSS instead of the viewport
//   --contains TEXT    with --selector, keep only matches whose text contains TEXT
//   --index N          with --selector, capture the Nth remaining match, counting from 0 (default 0)
//   --full             capture the whole page instead of the viewport
//   --width N          viewport width (default 1280)
//   --height N         viewport height (default 900)
//   --timeout MS       give up after this long (default 20000)
//   --chrome PATH      Chrome binary (default $CHROME, else Google Chrome on macOS)
//
// Output (stdout): {"out": "...", "url": "...", "clip": {x, y, width, height}}
// On failure it prints {"error": "..."} and exits with status 1.

import { spawn } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync, mkdirSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { parseArgs } from 'node:util';

const { values: opt } = parseArgs({
    options: {
        path: { type: 'string' },
        out: { type: 'string' },
        base: { type: 'string', default: 'http://localhost:8000' },
        as: { type: 'string' },
        selector: { type: 'string' },
        contains: { type: 'string' },
        index: { type: 'string', default: '0' },
        full: { type: 'boolean', default: false },
        width: { type: 'string', default: '1280' },
        height: { type: 'string', default: '900' },
        timeout: { type: 'string', default: '20000' },
        chrome: { type: 'string' },
    },
    strict: true,
});

function fail(message) {
    console.log(JSON.stringify({ error: message }));
    process.exit(1);
}

if (!opt.path?.startsWith('/')) fail('--path must start with "/"');
if (!opt.out) fail('--out is required');
if ((opt.contains || opt.index !== '0') && !opt.selector) fail('--contains and --index need --selector');
const index = Number(opt.index);
if (!Number.isInteger(index) || index < 0) fail('--index must be a whole number');
const width = Number(opt.width);
const height = Number(opt.height);
const timeout = Number(opt.timeout);
if (![width, height, timeout].every((n) => Number.isInteger(n) && n > 0)) {
    fail('--width, --height and --timeout must be positive integers');
}
const chrome = opt.chrome ?? process.env.CHROME ?? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const base = opt.base.replace(/\/$/, '');
const target = opt.as
    ? `${base}/__dev/log-me-in/${encodeURIComponent(opt.as)}?returnTo=${encodeURIComponent(opt.path)}`
    : base + opt.path;

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const deadline = Date.now() + timeout;
const profile = mkdtempSync(join(tmpdir(), 'screenshot-'));
const browser = spawn(
    chrome,
    [
        '--headless=new',
        '--disable-gpu',
        '--hide-scrollbars',
        '--remote-debugging-port=0',
        `--user-data-dir=${profile}`,
        'about:blank',
    ],
    { stdio: 'ignore' },
);
browser.on('error', (e) => fail(`cannot start Chrome (${chrome}): ${e.message}`));

const exited = new Promise((r) => browser.on('exit', r));

async function cleanup() {
    browser.kill();
    await exited;
    rmSync(profile, { recursive: true, force: true, maxRetries: 5 });
}

try {
    // Chrome writes its chosen port to DevToolsActivePort in the profile.
    let port;
    while (!port) {
        if (Date.now() > deadline) throw new Error('Chrome did not open its debugging port');
        try {
            port = readFileSync(join(profile, 'DevToolsActivePort'), 'utf8').split('\n')[0];
        } catch {
            await sleep(100);
        }
    }
    const tab = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, { method: 'PUT' })).json();
    const ws = new WebSocket(tab.webSocketDebuggerUrl);
    await new Promise((r, j) => {
        ws.addEventListener('open', r);
        ws.addEventListener('error', () => j(new Error('cannot connect to Chrome')));
    });
    let next = 0;
    const pending = new Map();
    const listeners = new Map();
    ws.addEventListener('message', (e) => {
        const m = JSON.parse(e.data);
        if (m.id) pending.get(m.id)?.(m);
        else listeners.get(m.method)?.(m.params);
    });
    const send = (method, params = {}) =>
        new Promise((r, j) => {
            const id = ++next;
            pending.set(id, (m) => (m.error ? j(new Error(`${method}: ${m.error.message}`)) : r(m.result)));
            ws.send(JSON.stringify({ id, method, params }));
        });
    const evaluate = async (expression) => {
        const res = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
        if (res.exceptionDetails) throw new Error(res.exceptionDetails.exception?.description ?? 'script failed');
        return res.result.value;
    };

    await send('Page.enable');
    await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false });
    const loaded = new Promise((r) => listeners.set('Page.loadEventFired', r));
    const nav = await send('Page.navigate', { url: target });
    if (nav.errorText) throw new Error(`cannot open ${target}: ${nav.errorText}`);
    await loaded;

    // Wait until the Inertia page has rendered, its fonts are in and, with --selector, the element exists.
    const find = `(() => {
        const all = [...document.querySelectorAll(${JSON.stringify(opt.selector ?? 'body')})];
        return all.filter((el) => el.textContent.includes(${JSON.stringify(opt.contains ?? '')}))[${index}];
    })()`;
    for (;;) {
        const ready = await evaluate(`(async () => {
            await document.fonts.ready;
            return document.readyState === 'complete' && [...document.body.children].some((el) => el.tagName !== 'SCRIPT') && !!${find};
        })()`);
        if (ready) break;
        if (Date.now() > deadline) {
            const at = await evaluate('location.href');
            throw new Error(opt.selector ? `no element matches the selector on ${at}` : `page did not render: ${at}`);
        }
        await sleep(200);
    }
    await sleep(300);

    const page = await evaluate(`(() => {
        for (const el of document.querySelectorAll('body *')) {
            const p = getComputedStyle(el).position;
            if (p === 'sticky' || p === 'fixed') el.style.position = 'static';
        }
        const el = ${opt.selector ? find : 'null'};
        const r = el ? el.getBoundingClientRect() : null;
        return {
            url: location.href,
            status: document.title,
            clip: r
                ? { x: r.x + scrollX, y: r.y + scrollY, width: r.width, height: r.height }
                : { x: 0, y: 0, width: ${width}, height: ${opt.full} ? document.documentElement.scrollHeight : ${height} },
        };
    })()`);
    const shot = await send('Page.captureScreenshot', {
        format: 'png',
        clip: { ...page.clip, scale: 1 },
        captureBeyondViewport: true,
    });
    const out = resolve(opt.out);
    mkdirSync(dirname(out), { recursive: true });
    writeFileSync(out, Buffer.from(shot.data, 'base64'));
    ws.close();
    await cleanup();
    console.log(JSON.stringify({ out, url: page.url, title: page.status, clip: page.clip }));
} catch (e) {
    await cleanup();
    fail(e.message);
}
