declare module "discord" {
    class ShardStats {
        Shards: ShardStat[]
    }

    class ShardStat {
        Guilds: number
    }

    export function sendEmbed(guildId: string, embed: object);
    export function stats(): ShardStats;
}