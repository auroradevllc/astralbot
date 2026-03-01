declare module "fs" {
    interface Buffer {

    }

    export function readFile(path: string, cb?: (err: Error | null, data: Buffer) => void): Promise<Buffer>;
}