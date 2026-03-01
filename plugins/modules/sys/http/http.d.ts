declare module "http" {
    interface Response {
        status: Number;
        headers: object;
        data: string | object | any;
    }

    export function head(url: string, cb?: (error: Error, res: Response) => void): Promise<Response>;
    export function head(url: string, args: {}, cb?: (error: Error, res: Response) => void): Promise<Response>;

    export function get(url: string, cb?: (error: Error, res: Response) => void): Promise<Response>;
    export function get(url: string, args: {}, cb?: (error: Error, res: Response) => void): Promise<Response>;

    export function post(url: string, cb?: (error: Error, res: Response) => void): Promise<Response>;
    export function post(url: string, args: {}, cb?: (error: Error, res: Response) => void): Promise<Response>;

    export function patch(url: string, cb?: (error: Error, res: Response) => void): Promise<Response>;
    export function patch(url: string, args: {}, cb?: (error: Error, res: Response) => void): Promise<Response>;

    export function del(url: string, cb?: (error: Error, res: Response) => void): Promise<Response>;
    export function del(url: string, args: {}, cb?: (error: Error, res: Response) => void): Promise<Response>;
}