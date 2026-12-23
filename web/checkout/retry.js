export const retryLimit = 3;
export const delay = n => Math.min(2 ** n, 30);
