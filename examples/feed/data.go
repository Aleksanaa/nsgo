package main

type author struct {
	id        string
	name      string
	handle    string
	bio       string
	followers string
	posts     int
}

type comment struct {
	id     string
	author string
	time   string
	body   string
	likes  int
}

type post struct {
	id       string
	category int // 0: Featured, 1: Following, 2: Trending, 3: Reviews
	authorID string
	time     string
	topicID  string
	title    string
	body     string
	likes    int
	comments []comment
}

type topic struct {
	id       string
	name     string
	tagline  string
	rating   string
	category string
	posts    int
}

var homeTabTitles = []string{"Featured", "Following", "Trending", "Reviews"}

var authors = []author{
	{id: "lin", name: "Lin Chen", handle: "@linchen", bio: "Mobile hardware & display calibration enthusiast.", followers: "14.2k", posts: 86},
	{id: "mira", name: "Mira Sato", handle: "@mirasato", bio: "Designing smooth motion and tactile native UI.", followers: "9.8k", posts: 54},
	{id: "devon", name: "Devon Park", handle: "@devonp", bio: "Daily driving handhelds, mechanical keyboards, and e-ink readers.", followers: "6.4k", posts: 41},
	{id: "aria", name: "Aria Zhou", handle: "@ariaz", bio: "Photography, mobile optics, and battery endurance tests.", followers: "21.5k", posts: 129},
}

var topics = []topic{
	{id: "pixel-9", name: "Pixel 9 Pro", tagline: "Compact flagship with LTPO OLED and 5x periscope", rating: "9.1", category: "Phones", posts: 3420},
	{id: "ipad-mini", name: "iPad mini 7", tagline: "Pocketable 8.3-inch reading and sketching slab", rating: "8.8", category: "Tablets", posts: 1980},
	{id: "motion-ui", name: "Native Motion", tagline: "Spring physics, gesture handoff, and 120 Hz frame pacing", rating: "9.6", category: "Design", posts: 870},
	{id: "camera-raw", name: "Mobile Optics", tagline: "1-inch sensors, RAW pipelines, and night-sky stacks", rating: "9.3", category: "Photography", posts: 2540},
}

var posts = []post{
	{
		id: "p1", category: 0, authorID: "mira", time: "12m ago", topicID: "motion-ui",
		title: "Why critically damped springs feel faster than ease-out curves",
		body:  "When a horizontal pager hands off directly from a PanValues gesture into a spring, preserving the finger's release velocity eliminates the dead pause between drag and settle. Pairing it with a frame-clock interpolated tab indicator keeps every frame locked to display refresh.",
		likes: 284,
		comments: []comment{
			{id: "c1", author: "Lin Chen", time: "8m ago", body: "Edge resistance via core.Resist makes the boundary feel physical without fighting vertical scroll.", likes: 31},
			{id: "c2", author: "Devon Park", time: "4m ago", body: "Love how the covered page shifts -22% with a subtle scrim instead of just popping away.", likes: 19},
		},
	},
	{
		id: "p2", category: 0, authorID: "lin", time: "45m ago", topicID: "pixel-9",
		title: "One week with a compact flagship: battery & thermal notes",
		body:  "After seven days of mixed LTE and Wi-Fi use, screen-on time consistently lands around 7.5 hours. The matte rails stay cool during navigation and the flat display makes edge-swipe gestures effortless.",
		likes: 192,
		comments: []comment{
			{id: "c3", author: "Aria Zhou", time: "22m ago", body: "Flat glass really is the biggest ergonomic upgrade for edge back gestures.", likes: 27},
		},
	},
	{
		id: "p3", category: 0, authorID: "aria", time: "2h ago", topicID: "camera-raw",
		title: "Dusk street shots on a 5x telephoto lens",
		body:  "Compressed perspective turns ordinary crosswalks into layered compositions. Shooting at -0.7 EV preserves neon highlights while keeping shadow grain clean.",
		likes: 416,
		comments: []comment{
			{id: "c4", author: "Mira Sato", time: "1h ago", body: "The highlight roll-off looks surprisingly filmic.", likes: 14},
		},
	},
	{
		id: "p4", category: 1, authorID: "devon", time: "3h ago", topicID: "ipad-mini",
		title: "Master-detail split layouts on 8-inch tablets",
		body:  "In portrait, a bottom bar and full-screen push stack keep everything within thumb reach. Rotate to landscape and the exact same view tree splits into a resizable list and detail pane without losing scroll position.",
		likes: 158,
		comments: []comment{
			{id: "c5", author: "Lin Chen", time: "2h ago", body: "Keeping one tree across size classes is the secret to preserving state on resize.", likes: 22},
		},
	},
	{
		id: "p5", category: 2, authorID: "aria", time: "5h ago", topicID: "camera-raw",
		title: "Comparing 24mm vs 35mm main lenses for travel",
		body:  "35mm forces cleaner framing and reduces edge distortion on architecture, while 24mm shines in tight alleys and indoor spaces.",
		likes: 530,
		comments: []comment{
			{id: "c6", author: "Devon Park", time: "4h ago", body: "35mm main + 85mm tele is my favorite two-lens pairing.", likes: 45},
		},
	},
	{
		id: "p6", category: 3, authorID: "lin", time: "1d ago", topicID: "pixel-9",
		title: "Long-term display uniformity and PWM measurements",
		body:  "Measured across 10% to 100% brightness: grayscale tracking stays under Delta E 1.4 with clean low-brightness uniformity.",
		likes: 239,
		comments: []comment{
			{id: "c7", author: "Mira Sato", time: "18h ago", body: "Thanks for sharing the low-brightness measurements!", likes: 16},
		},
	},
}

func findAuthor(id string) author {
	for _, a := range authors {
		if a.id == id {
			return a
		}
	}
	return authors[0]
}

func findTopic(id string) topic {
	for _, t := range topics {
		if t.id == id {
			return t
		}
	}
	return topics[0]
}

func findPost(id string) post {
	for _, p := range posts {
		if p.id == id {
			return p
		}
	}
	return posts[0]
}

func postsForCategory(cat int) []post {
	if cat == 0 {
		return posts
	}
	var out []post
	for _, p := range posts {
		if p.category == cat {
			out = append(out, p)
		}
	}
	return out
}

func postsForTopic(topicID string) []post {
	var out []post
	for _, p := range posts {
		if p.topicID == topicID {
			out = append(out, p)
		}
	}
	return out
}

func postsForAuthor(authorID string) []post {
	var out []post
	for _, p := range posts {
		if p.authorID == authorID {
			out = append(out, p)
		}
	}
	return out
}
