declare module "*/wails/runtime.js" {
  export const Call: { ByName(name: string, ...args: unknown[]): Promise<unknown> & { cancel(): void } };
  export const System: { IsDarkMode(): Promise<boolean> };
  export const Events: { On(name: string, callback: () => void): () => void };
}
