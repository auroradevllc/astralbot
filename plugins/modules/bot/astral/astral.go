package astral

import (
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/auroradevllc/astralbot/plugins/modules/require"
	"github.com/auroradevllc/astralbot/plugins/modules/sys/promisify"
	"github.com/dop251/goja"
)

func init() {
	require.RegisterNativeModule("astral", Loader)
}

func Loader(client astral.Client, runtime *goja.Runtime, loop *eventloop.EventLoop, module *goja.Object) {
	o := module.Get("exports").(*goja.Object)

	o.Set("on", onFunc(runtime, loop, client))

	o.Set("ChannelText", astral.ChannelTypeText)
	/*o.Set("DirectMessage", discord.DirectMessage)
	o.Set("GuildVoice", discord.GuildVoice)
	o.Set("GuildCategory", discord.GuildCategory)
	o.Set("GuildNews", discord.GuildNews)*/

	generateClientMappings()

	for jsName, method := range stateMethods {
		o.Set(jsName, promisify.Promisify(runtime, stateMethod(runtime, loop, method)))
	}
}
