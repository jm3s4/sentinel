package blocklist

// Manager handles blocklist operations including fetching, caching,
// updating, and resolving domains from blocklists.
type Manager struct {
	registry Registry
	cache    Cache
	fetcher  Fetcher
	parser   Parser
}
