package api

type catalog struct {
	latest string
	images map[string]string
}

func (c catalog) Latest() string {
	return c.images[c.latest]
}

func (c catalog) ByID(id string) (string, bool) {
	url, ok := c.images[id]
	return url, ok
}

var previews = catalog{
	latest: "ocean",
	images: map[string]string{
		"forest": "/images/forest.webp",
		"ocean":  "/images/ocean.webp",
	},
}
