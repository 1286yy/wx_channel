const fs = require('fs');
const path = require('path');
const vm = require('vm');

const sandbox = { URL, encodeURIComponent };
sandbox.window = sandbox;
vm.createContext(sandbox);
const file = path.resolve(__dirname, 'batch-options.js');
vm.runInContext(fs.readFileSync(file, 'utf8'), sandbox, { filename: file });

function assertEqual(actual, expected, message) {
    if (actual !== expected) {
        throw new Error(`${message}\nactual:   ${actual}\nexpected: ${expected}`);
    }
}

const video = {
    id: 'video-1',
    videoUrl: 'https://finder.video.qq.com/video?token=abc',
    spec: [
        { fileFormat: 'xWT1080', width: 1080, height: 1920 },
        { fileFormat: 'xWT720', width: 720, height: 1280 },
    ],
};

const best = sandbox.BatchDownloadOptions.prepareVideo(video, { outputMode: 'video', quality: 'best' });
assertEqual(best.fileFormat, 'xWT1080', 'best quality should select the largest spec');
assertEqual(best.resolution, '1080x1920', 'selected resolution should be preserved');
assertEqual(new URL(best.videoUrl).searchParams.get('X-snsvideoflag'), 'xWT1080', 'quality flag should be written to the URL');

const fallback = sandbox.BatchDownloadOptions.prepareVideo(video, { outputMode: 'video', quality: '900' });
assertEqual(fallback.fileFormat, 'xWT720', 'missing target should select the closest lower spec');

const audio = sandbox.BatchDownloadOptions.prepareVideo(video, { outputMode: 'audio', quality: 'best' });
assertEqual(audio.outputMode, 'audio', 'audio mode should be preserved');
assertEqual(audio.fileFormat, undefined, 'audio mode should not force a video quality');
assertEqual(audio.videoUrl, video.videoUrl, 'audio mode should keep the original URL');
