declare module "commands" {
    interface Context {
        usage(...usage:any)
        send(text: string)
        sendf(format: string, ...args:any)
        reply(text: string)
        replyf(format: string, ...args:any)
        replyTo(to: bigint, text: string)
    }

    export function on(command: string, handler: (ctx: Context) => void);
}