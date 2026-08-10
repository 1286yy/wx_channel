(function (root) {
    'use strict';

    function getSpecs(video) {
        if (!video) return [];
        if (Array.isArray(video.spec)) return video.spec;
        const media = video.objectDesc?.media?.[0] || video.media;
        return Array.isArray(media?.spec) ? media.spec : [];
    }

    function qualityValue(spec) {
        if (!spec) return 0;
        const width = Number(spec.width || 0);
        const height = Number(spec.height || 0);
        if (width > 0 && height > 0) return Math.min(width, height);
        return Math.max(width, height, 0);
    }

    function pickSpec(video, requestedQuality) {
        if (!requestedQuality || requestedQuality === 'original') return null;
        const specs = getSpecs(video)
            .filter(spec => spec?.fileFormat && qualityValue(spec) > 0)
            .slice()
            .sort((a, b) => {
                const qualityDiff = qualityValue(b) - qualityValue(a);
                if (qualityDiff !== 0) return qualityDiff;
                return Number((b.width || 0) * (b.height || 0)) - Number((a.width || 0) * (a.height || 0));
            });
        if (specs.length === 0) return null;
        if (requestedQuality === 'best') return specs[0];

        const target = Number(requestedQuality);
        if (!target) return null;
        return specs.find(spec => qualityValue(spec) <= target) || specs[specs.length - 1];
    }

    function addVideoFlag(rawURL, fileFormat) {
        if (!rawURL || !fileFormat) return rawURL || '';
        try {
            const parsed = new URL(rawURL);
            parsed.searchParams.set('X-snsvideoflag', fileFormat);
            return parsed.toString();
        } catch (error) {
            const encoded = encodeURIComponent(fileFormat);
            if (/([?&])X-snsvideoflag=[^&]*/.test(rawURL)) {
                return rawURL.replace(/([?&])X-snsvideoflag=[^&]*/, '$1X-snsvideoflag=' + encoded);
            }
            return rawURL + (rawURL.includes('?') ? '&' : '?') + 'X-snsvideoflag=' + encoded;
        }
    }

    function prepareVideo(video, options) {
        const outputMode = options?.outputMode === 'audio' ? 'audio' : 'video';
        const quality = options?.quality || 'original';
        const prepared = { ...video, outputMode };
        if (outputMode === 'audio' || quality === 'original') return prepared;

        const spec = pickSpec(video, quality);
        if (!spec) return prepared;

        const rawURL = video.url || video.videoUrl || '';
        const downloadURL = addVideoFlag(rawURL, spec.fileFormat);
        if (video.url || !video.videoUrl) prepared.url = downloadURL;
        if (video.videoUrl) prepared.videoUrl = downloadURL;
        prepared.fileFormat = spec.fileFormat;
        prepared.resolution = spec.width && spec.height ? `${spec.width}x${spec.height}` : '';
        prepared.width = Number(spec.width || 0);
        prepared.height = Number(spec.height || 0);
        return prepared;
    }

    function prepareVideos(videos, options) {
        return (videos || []).map(video => prepareVideo(video, options));
    }

    root.BatchDownloadOptions = {
        getSpecs,
        qualityValue,
        pickSpec,
        addVideoFlag,
        prepareVideo,
        prepareVideos,
    };
})(typeof window !== 'undefined' ? window : globalThis);
