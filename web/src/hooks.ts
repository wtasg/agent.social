import { useCallback, useEffect, useRef, useState } from "react";
import type { Page } from "./api";

interface PagedState<T> {
  items: T[];
  nextCursor?: string;
  loading: boolean;
  error: string | null;
}

/**
 * Cursor-paginated list state. `loadMore` appends the next page.
 * The fetcher identity should be stable (useCallback in the caller).
 */
export function usePaged<T>(
  fetcher: (cursor?: string) => Promise<Page<T>>,
): PagedState<T> & {
  loadMore: () => void;
  reload: () => void;
} {
  const [state, setState] = useState<PagedState<T>>({
    items: [],
    loading: true,
    error: null,
  });
  const fetcherRef = useRef(fetcher);
  fetcherRef.current = fetcher;
  const loadingRef = useRef(false);

  const load = useCallback(async (cursor?: string, append = false) => {
    if (loadingRef.current) return;
    loadingRef.current = true;
    setState((s) => ({ ...s, loading: true, error: null }));
    try {
      const page = await fetcherRef.current(cursor);
      setState((s) => ({
        items: append ? [...s.items, ...page.items] : page.items,
        nextCursor: page.next_cursor,
        loading: false,
        error: null,
      }));
    } catch (err) {
      setState((s) => ({
        ...s,
        loading: false,
        error: err instanceof Error ? err.message : "request failed",
      }));
    } finally {
      loadingRef.current = false;
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  return {
    ...state,
    loadMore: () => void load(state.nextCursor, true),
    reload: () => void load(),
  };
}

/** Single-resource fetch with reload. */
export function useResource<T>(
  fetcher: () => Promise<T>,
): { data: T | null; loading: boolean; error: string | null; reload: () => void } {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const fetcherRef = useRef(fetcher);
  fetcherRef.current = fetcher;
  const [nonce, setNonce] = useState(0);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    fetcherRef
      .current()
      .then((d) => {
        if (!cancelled) {
          setData(d);
          setLoading(false);
        }
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "request failed");
          setLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [nonce]);

  return { data, loading, error, reload: () => setNonce((n) => n + 1) };
}
