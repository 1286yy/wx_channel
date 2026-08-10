const fs = require('fs');
const path = require('path');
const vm = require('vm');

function loadBatchModule() {
  const sandbox = {
    console: { log() {}, error() {}, warn() {} },
    window: {},
    document: {
      querySelector() { return null; },
      createElement() { return { style: {}, appendChild() {}, click() {} }; },
      head: { appendChild() {} },
      body: { appendChild() {} },
      getElementById() { return null; },
      addEventListener() {},
      removeEventListener() {},
    },
    location: {
      href: 'https://channels.weixin.qq.com/web/pages/home',
      origin: 'https://channels.weixin.qq.com',
      pathname: '/web/pages/home',
    },
    navigator: { userAgent: 'node-test' },
    fetch() { throw new Error('fetch should not be called in quality tests'); },
    Blob: function Blob() {},
    URL,
    setTimeout,
    clearTimeout,
    Date,
    encodeURIComponent,
    __wx_log() {},
  };

  sandbox.window = sandbox;
  vm.createContext(sandbox);
  for (const filename of ['download.js', 'batch_download.js']) {
    const file = path.resolve(__dirname, filename);
    vm.runInContext(fs.readFileSync(file, 'utf8'), sandbox, { filename: file });
  }
  return sandbox;
}

function assertEqual(actual, expected, message) {
  if (actual !== expected) {
    throw new Error(`${message}\nactual:   ${actual}\nexpected: ${expected}`);
  }
}

function main() {
  const sandbox = loadBatchModule();
  const video = {
    spec: [
      { fileFormat: 'xWT1080', width: 1080, height: 1920 },
      { fileFormat: 'xWT720', width: 720, height: 1280 },
      { fileFormat: 'xWT480', width: 480, height: 854 },
    ],
  };

  const qualities = sandbox.__wx_channels_collect_batch_qualities__([video]);
  assertEqual(Array.from(qualities).join(','), '1080,720,480', 'qualities should be unique and descending');
  assertEqual(sandbox.__wx_channels_pick_batch_spec__(video, 'original'), null, 'original should not select a spec');
  assertEqual(sandbox.__wx_channels_pick_batch_spec__(video, 'best').fileFormat, 'xWT1080', 'best should use the largest spec');
  assertEqual(sandbox.__wx_channels_pick_batch_spec__(video, '1080').fileFormat, 'xWT1080', 'exact quality should match');
  assertEqual(sandbox.__wx_channels_pick_batch_spec__(video, '900').fileFormat, 'xWT720', 'missing quality should fall back below target');
  assertEqual(sandbox.__wx_channels_pick_batch_spec__(video, '360').fileFormat, 'xWT480', 'target below all specs should use the closest available spec');

  const rawVideo = {
    objectDesc: {
      media: [{ spec: [{ fileFormat: 'raw720', width: 1280, height: 720 }] }],
    },
  };
  assertEqual(sandbox.__wx_channels_pick_batch_spec__(rawVideo, 'best').fileFormat, 'raw720', 'raw feed data should expose specs');
}

main();
