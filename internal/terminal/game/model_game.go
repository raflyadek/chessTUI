package game

import (
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/timer"
	tea "charm.land/bubbletea/v2"
	"github.com/raflyadek/chessTUI/internal/engine"
	"github.com/raflyadek/chessTUI/internal/middleware"
)

// delegate view
type activePlayer int

const defaultTime = 1 * time.Minute
const (
	whitePlayer activePlayer = iota
	blackPlayer
)

type GameModel struct {
	board       [8][8]string
	blackTimer  timer.Model
	whiteTimer  timer.Model
	player      activePlayer
	moveInput   textinput.Model
	historyMove []string
	flipped     bool
	isLocal     bool
	isLan       bool
	state       *engine.GameState
	width       int
	height      int
	err         string
	// Add these fields to your existing GameModel struct:
	room        *middleware.Room
	player2     *middleware.Player
	whiteTime   time.Duration
	blackTime   time.Duration
	mySide      middleware.Side
	currentTurn middleware.Side
	online      bool
	opponentOut bool
}

type clockTickMsg time.Time

func (m GameModel) Init() tea.Cmd {
	tickCmd := tea.Tick(time.Second, func(t time.Time) tea.Msg { return clockTickMsg(t) })
	if m.online && m.player2 != nil {
		return tea.Batch(
			tickCmd, waitForRoomEvent(m.player2.Events),
		)
	}
	return tickCmd
}
func waitForRoomEvent(ch <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

func InitGameModel() GameModel {
	input := textinput.New()
	input.Placeholder = "Enter move (e.g. e2e4)"
	input.SetWidth(30)
	input.Focus()
	state := engine.NewGameState()
	// tf := middleware.TimeFormat{}
	return GameModel{
		board: state.InitBoard(),
		state: state,
		// whiteTimer: timer.New(defaultTime),
		// blackTimer: timer.New(defaultTime),
		whiteTime: defaultTime,
		blackTime: defaultTime,
		// whiteTime: ,
		moveInput: input,
	}
}

// InitOnlineGameModel initializes GameModel for an SSH LAN match
func InitOnlineGameModel(
	room *middleware.Room,
	player *middleware.Player,
	assigned middleware.Side,
	// turn middleware.Side,
	tf middleware.TimeFormat,
	board [8][8]string,
) GameModel {
	m := InitGameModel()
	m.room = room
	m.player2 = player
	m.mySide = assigned
	// if turn == "" {
	// 	turn = middleware.SideWhite
	// }
	m.currentTurn = middleware.SideWhite
	m.online = true
	m.board = board
	m.flipped = (assigned == middleware.SideBlack) // Auto-flip for Black!
	m.whiteTime = tf.Initial
	m.blackTime = tf.Initial

	// Set clocks from the room's chosen TimeFormat
	if tf.Initial > 0 {
		m.whiteTimer = timer.New(tf.Initial)
		m.blackTimer = timer.New(tf.Initial)
	}
	return m
}
