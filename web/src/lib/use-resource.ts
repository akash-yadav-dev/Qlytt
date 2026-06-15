"use client";

import { useCallback, useEffect, useRef, useState } from "react";

interface ResourceState<T> {
  data?: T;
  error?: Error;
  loading: boolean;
  refreshing: boolean;
}

export function useResource<T>(loader: () => Promise<T>, refreshMs = 0) {
  const loaderRef = useRef(loader);
  const mountedRef = useRef(false);
  const [state, setState] = useState<ResourceState<T>>({ loading: true, refreshing: false });

  useEffect(() => {
    loaderRef.current = loader;
  }, [loader]);

  const load = useCallback(async (showRefreshing: boolean) => {
    if (showRefreshing) {
      setState((current) => ({ ...current, refreshing: true, error: undefined }));
    }
    try {
      const data = await loaderRef.current();
      if (mountedRef.current) setState({ data, loading: false, refreshing: false });
    } catch (caught) {
      if (!mountedRef.current) return;
      const error = caught instanceof Error ? caught : new Error(String(caught));
      setState((current) => ({ ...current, error, loading: false, refreshing: false }));
    }
  }, []);

  useEffect(() => {
    mountedRef.current = true;
    const initialLoad = async () => {
      try {
        const data = await loaderRef.current();
        if (mountedRef.current) setState({ data, loading: false, refreshing: false });
      } catch (caught) {
        if (!mountedRef.current) return;
        const error = caught instanceof Error ? caught : new Error(String(caught));
        setState({ error, loading: false, refreshing: false });
      }
    };
    void initialLoad();

    const timer = refreshMs > 0
      ? window.setInterval(() => void load(true), refreshMs)
      : undefined;

    return () => {
      mountedRef.current = false;
      if (timer !== undefined) window.clearInterval(timer);
    };
  }, [load, refreshMs]);

  return { ...state, refresh: () => load(true) };
}
