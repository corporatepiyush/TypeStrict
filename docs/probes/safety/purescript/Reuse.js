export const openF = (k) => k({ open: true });
export const close = (k) => (h) => { h.open = false; return k(h); };
export const readF = (h) => () => console.log(h.open ? "data" : "READ AFTER CLOSE");
