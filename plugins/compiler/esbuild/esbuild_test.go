package esbuild

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var src = `
import 'astral';
import 'http';

const botsUrl = 'https://top.gg/api/bots/BOT_ID/stats'

class Test {
}

setInterval(function() {
    astral.stats()
        .then((stats) => {
            let shards = [];

            for (let shard of stats.Shards) {
                shards.push(shard.Guilds);
            }

            let url = botsUrl.replace('BOT_ID', astral.currentUser);

            return http.post(url, {
                headers: {
                    'Authorization': ''
                },
                body: {
                    shards: stats.Shards.length
                }
            });
        });
}, 60000);
`

var _ = Describe("esbuild", func() {
	Context("Transformation", func() {
		It("Should transform scripts to ES5", func() {
			transformer := NewTransformer()

			out, err := transformer.Transform(src, "test.js")

			Expect(err).To(BeNil())
			Expect(out).ToNot(BeEmpty())
		})
	})
})
