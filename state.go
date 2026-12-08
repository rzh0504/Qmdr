package main

import (
	"context"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/history"
	"github.com/rzh0504/qmdr/internal/qqmusic"
	"github.com/rzh0504/qmdr/internal/tag"
)

// searchState is the search page: the query, whether a fetch is running,
// and its result or error. The explore fields hold what the page shows
// before a search.
type searchState struct {
	slot asyncSlot

	query       *ui.Signal[string]
	loading     bool
	searched    bool
	err         string
	results     []Song
	searchID    string
	page        int
	hasMore     bool
	loadingMore bool
	scroll      *ui.ScrollState

	hotSearches    []string
	hotDay         string
	hotSlot        asyncSlot
	hotLoading     bool
	charts         []chartPreview
	exploreDay     string
	exploreSlot    asyncSlot
	exploreLoading bool
	exploreLoaded  bool
}

// chartPreview is one toplist card on the search page.
type chartPreview struct {
	id    int
	name  string
	songs []Song
	err   string
}

// playlistState is the playlists page: the list on the left, the songs of
// the selected one on the right, and the song selection between them.
type playlistState struct {
	slot      asyncSlot
	songsSlot asyncSlot

	listScroll  *ui.ScrollState
	songsScroll *ui.ScrollState

	owner        string
	loading      bool
	refreshing   bool
	loadingSongs bool
	err          string
	notice       string

	items    []Playlist
	selected int
	songs    []Song
	songsRev *ui.Signal[int]

	selecting     bool
	selectingSig  *ui.Signal[bool]
	selectedMids  map[string]bool
	selectedSet   *ui.Set[string]
	suppressClick bool

	musicIDOpen  *ui.Signal[bool]
	musicIDInput *ui.Signal[string]
	musicIDErr   string
}

// resetFetches invalidates a playlists fetch and a songs fetch in flight,
// as a login or owner switch does.
func (s *playlistState) resetFetches() {
	s.slot.reset()
	s.songsSlot.reset()
}

// queueState is the download queue: pending songs, the running items, and
// the identity of the run for cancelling it or one task of it.
type queueState struct {
	pending     []Song
	items       []QueueItem
	filter      int
	scroll      *ui.ScrollState
	seq         int
	downloading bool
	runID       int
	cancel      context.CancelFunc

	taskMu      sync.Mutex
	taskCancels map[int]context.CancelFunc

	// rowSigs carries each row's live state, so a progress tick repaints
	// one row instead of rebuilding the page.
	rowSigs map[int]*ui.Signal[queueRowState]
}

// queueRowState is what a queue row shows that changes while it lives.
type queueRowState struct {
	status   QueueStatus
	progress float64
	err      string
	size     int64
	quality  string
}

// contextMenuState is the app's own context menu, drawn with the smooth
// corners the system menu cannot take.
type contextMenuState struct {
	open  bool
	x, y  float32
	items []menuAction
}

type menuAction struct {
	label     string
	disabled  bool
	separator bool
	run       func()
}

// updatePrompt is the in-app "new version available" dialog. notes 来自
// mygo 清单（CHANGELOG 的版本章节）；url 是回退的发布页地址。
type updatePrompt struct {
	open    *ui.Signal[bool]
	version string
	notes   string
	detail  string
	url     string
}

// historyState is the download history page and its store handle.
type historyState struct {
	store        *history.Store
	items        []history.Record
	backlog      []history.Record
	logBacklog   []LogEntry
	count        int
	bytes        int64
	err          string
	loading      bool
	confirmClear *ui.Signal[bool]
	scroll       *ui.ScrollState

	selecting     bool
	selectedIDs   map[int64]bool
	suppressClick bool

	confirmDelete *ui.Signal[bool]
	deleteIDs     []int64
}

// coverState caches fetched cover bitmaps and throttles their fetches.
// sigs tells the elements showing a cover when its fetch lands, so a
// loaded cover repaints itself instead of rebuilding the page.
type coverState struct {
	cache   map[string]coverEntry
	loading map[string]bool
	sem     chan struct{}
	sigs    map[string]*ui.Signal[int]
}

// metadataCoverState shares cover bytes between songs of the same album and
// lets concurrent downloads of one album wait on a single fetch.
type metadataCoverState struct {
	mu      sync.Mutex
	cache   map[string]metadataCover
	order   []string
	pending map[string]*metadataCoverCall
}

type metadataCover struct {
	data []byte
	mime string
}

type metadataCoverCall struct {
	done chan struct{}
	data []byte
	mime string
	err  error
}

// tagStudioState is the Tag Studio page: where the file list comes from,
// which file is selected, and the draft tag being edited.
type tagStudioState struct {
	readSlot  asyncSlot
	metaSlot  asyncSlot
	lyricSlot asyncSlot
	saveSlot  asyncSlot

	source         string // "history" or "files"
	historyEntries []tagEntry
	fileEntries    []tagEntry
	selected       int
	filter         *ui.Signal[string]
	sourceAnim     *ui.Animated
	sortBy         string // 下载时间（默认顺序）、标题、艺人或专辑
	historyReady   bool
	loading        bool
	loadedPath     string

	draft     tag.Info
	original  tag.Info
	cover     *ui.Bitmap
	trackText string
	discText  string
	dirty     bool
	saving    bool

	metaBusy  bool
	lyricBusy bool

	// listScroll and batchScroll keep the two lists where the user left
	// them while the page re-renders.
	listScroll  *ui.ScrollState
	batchScroll *ui.ScrollState

	// 表单字段的信号：输入框编辑它们，改动写回 draft，外部加载或
	// 补全写回它们，输入框在页面更新时保留焦点和文本。
	fTitle, fArtist, fAlbum, fDate, fGenre, fLanguage *ui.Signal[string]
	fComposer, fLyricist, fTrack, fDisc, fLyrics       *ui.Signal[string]

	// 批量模式：批量补全工作台。
	batchMode    bool
	batchModeSig *ui.Signal[bool]
	picked       map[string]bool   // pathKey → 已勾选的条目
	batchResults map[string]string // pathKey → 已补全 / 无更新 / 失败
	batchConfirm *ui.Signal[bool]
	batchBusy    bool
	batchDone    int
	batchTotal   int

	confirmDiscard *ui.Signal[bool]
	pendingAction  func()

	// confirmLyricsOverwrite guards the lyric fetch: fetching over lyrics
	// the user edited in the draft asks before replacing them.
	confirmLyricsOverwrite *ui.Signal[bool]

	// matchModal searches QQ Music for a song to bind to an entry without
	// one, unlocking the completion, lyric and cover lookups for it.
	matchOpen    *ui.Signal[bool]
	matchFor     string
	matchSlot    asyncSlot
	matchQuery   *ui.Signal[string]
	matchResults []qqmusic.Song
	matchLoading bool
	matchErr     string
}

// syncFormSignals writes the draft into the form's signals, so the fields
// follow a file being loaded, a match being bound or a completion.
func (s *tagStudioState) syncFormSignals() {
	s.fTitle.Set(s.draft.Title)
	s.fArtist.Set(s.draft.Artist)
	s.fAlbum.Set(s.draft.Album)
	s.fDate.Set(s.draft.Date)
	s.fGenre.Set(s.draft.Genre)
	s.fLanguage.Set(s.draft.Language)
	s.fComposer.Set(s.draft.Composer)
	s.fLyricist.Set(s.draft.Lyricist)
	s.fTrack.Set(s.trackText)
	s.fDisc.Set(s.discText)
	s.fLyrics.Set(s.draft.Lyrics)
}

// tagEntry is one file the Tag Studio list offers. The history fields are
// empty for files opened from disk that the download history does not know.
type tagEntry struct {
	path      string
	historyID int64
	songMID   string
	albumMID  string
	title     string
	artist    string
	album     string
	size      int64
	info      tag.Info
	cover     *ui.Bitmap // info.Cover decoded once, when the entry is loaded
	loaded    bool
	err       string
	missing   bool
}

// loginState is the account chip and the QR login dialog.
type loginState struct {
	loggedIn  bool
	userID    string
	loginType string
	nick      string
	avatar    *ui.Bitmap
	vip       qqmusic.VipInfo

	profileSlot    asyncSlot
	profileFor     string
	profileLoading bool
	profileDone    bool

	qrOpen   *ui.Signal[bool]
	qrFailed bool
	qrSeq    int
	qrType   string
	qrStatus string
	qrBitmap *ui.Bitmap
	qrCancel context.CancelFunc

	confirmLogout *ui.Signal[bool]
}
