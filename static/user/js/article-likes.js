const mounted = new WeakSet();

async function requestLike(endpoint, options) {
    const response = await fetch(endpoint, {cache: 'no-store', ...options});
    if (!response.ok) throw new Error('Article like request failed');
    const result = await response.json();
    return result.payload;
}

export function mountArticleLikes(widget) {
    if (mounted.has(widget)) return;
    mounted.add(widget);

    const endpoint = widget.dataset.articleLike;
    const button = widget.querySelector('button');
    const count = widget.querySelector('#article-like-count');
    const status = widget.querySelector('[role="status"]');
    let csrfToken = '';
    let tokenLoadedAt = 0;

    function renderState(state) {
        button.setAttribute('aria-pressed', String(state.liked));
        count.textContent = String(state.count);
    }

    async function refresh() {
        const state = await requestLike(endpoint);
        csrfToken = state.csrfToken;
        tokenLoadedAt = Date.now();
        renderState(state);
    }

    async function run(action) {
        button.disabled = true;
        status.textContent = '';
        try {
            await action();
        } catch {
            csrfToken = '';
            status.textContent = '点赞暂时不可用，请重试。';
        } finally {
            button.disabled = false;
        }
    }

    button.addEventListener('click', () => {
        const liked = button.getAttribute('aria-pressed') !== 'true';
        run(async () => {
            if (!csrfToken || Date.now() - tokenLoadedAt > 25 * 60 * 1000) await refresh();
            renderState(await requestLike(endpoint, {
                method: 'POST',
                headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
                body: JSON.stringify({liked}),
            }));
        });
    });
    run(refresh);
}
