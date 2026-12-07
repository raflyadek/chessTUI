package game

import (
	"time"

	"charm.land/bubbles/v2/timer"
	tea "charm.land/bubbletea/v2"
	"github.com/raflyadek/chessTUI/internal/middleware"
)

//update delegate

func (m GameModel) Update(msg tea.Msg) (GameModel, tea.Cmd) {
	//from to, move generator
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case middleware.MoveUpdatedMsg:
		m.board = msg.Board
		m.currentTurn = msg.Next
		m.historyMove = msg.History
		m.err = ""

		if m.state != nil && msg.IsCheckMate {
			m.state.IsCheckMate = true
		}
		//timer
		// var timerCmd tea.Cmd
		if msg.Next == middleware.SideBlack {
			m.player = blackPlayer
			// timerCmd = m.blackTimer.Init()
		} else {
			m.player = whitePlayer
			// timerCmd = m.whiteTimer.Init()
		}
		return m, waitForRoomEvent(m.player2.Events)
	case middleware.OpponentDisconnectedMsg:
		m.opponentOut = true
		m.err = "Opponent disconnected from the match"
		return m, nil
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		if m.state != nil && m.state.IsCheckMate {
			switch msg.String() {
			case "q", "esc":
				m.LeaveRoom()
				return m, func() tea.Msg {
					return BackToMenu{}
				}
			case "ctrl+c":
				m.LeaveRoom()
				return m, tea.Quit
			case "r":
				m.err = "Review mode (redo/undo) coming soon"
				return m, nil
			case "p":
				m.err = "Rematch mode coming soon"
				return m, nil
			default:
				return m, nil
			}
		}
		switch msg.String() {
		case "ctrl+c":
			m.LeaveRoom()
			return m, tea.Quit
		case "esc", "q":
			m.LeaveRoom()
			return m, func() tea.Msg {
				return BackToMenu{}
			}
		case "ctrl+f":
			m.flipped = !m.flipped
			return m, nil
		case "enter":
			move := m.moveInput.Value()
			m.moveInput.Reset()

			// Online/local SSH multiplayer path
			if m.online && m.room != nil {
				if m.opponentOut {
					m.err = "Match ended: opponent disconnected"
					return m, nil
				}
				//history
				// history := m.state.HistoryMoveHelper(move, m.board)
				// m.historyMove = append(m.historyMove, history)
				if err := m.room.SubmitMove(m.mySide, move); err != nil {
					m.err = err.Error()
					return m, nil
				}
				//checkmate
				if m.state.IsCheckMate {
					m.err = "White won!"
					return m, nil
				}
				// m.historyMove = append(m.historyMove, history)
				m.err = ""
				// cmd = m.switchPlayer()
				return m, cmd
			}

			// local play path
			board, history, err, checkmate := m.state.PlayGameTUI(m.board, move)
			if checkmate {
				m.state.IsCheckMate = true
			}
			if err != nil {
				// m.state.IsCheckMate = true
				m.err = err.Error()
				m.moveInput.Reset()
				return m, nil
			}
			//add history
			// history := m.state.HistoryMoveHelper(move, m.board)
			m.historyMove = append(m.historyMove, history)
			// if m.state.IsCheckMate {
			// 	m.checkmatee = "checkmateee"
			// } else {
			// 	m.checkmatee = "not checkmate??"
			// }

			m.err = ""
			m.board = board
			cmd = m.switchPlayer()
			return m, cmd
		default:
			m.moveInput, cmd = m.moveInput.Update(msg)
		}
	case timer.TickMsg:
		// 	if msg.ID == m.whiteTimer.ID() {
		// 		var tickCmd tea.Cmd
		// 		m.whiteTimer, tickCmd = m.whiteTimer.Update(msg)
		// 		if m.currentTurn != middleware.SideWhite {
		//
		// 			// m.whiteTimer. += msg.Timeout
		// 		}
		// 		return m, tickCmd
		// 	}
		// 	if msg.ID == m.blackTimer.ID() {
		// 		var tickCmd tea.Cmd
		// 		m.blackTimer, tickCmd = m.blackTimer.Update(msg)
		// 		if m.currentTurn != middleware.SideBlack {
		// 			// m.blackTimer.Timeout += msg.Timeout
		// 		}
		// 		return m, tickCmd
		// 	}

		// if msg.ID == m.whiteTimer.ID() && m.player == whitePlayer {
		// 	m.whiteTimer, cmd = m.whiteTimer.Update(msg)
		// } else if msg.ID == m.blackTimer.ID() && m.player == blackPlayer {
		// 	m.blackTimer, cmd = m.blackTimer.Update(msg)
		// } // cmd = tea.Batch(whiteCmd, blackCmd)
	case clockTickMsg:
		if m.opponentOut || m.state.IsTimeOut || m.state.IsCheckMate {
			return m, nil
		}
		if m.currentTurn == middleware.SideBlack {
			if m.blackTime > 0 {
				m.blackTime -= time.Second
				if m.blackTime <= 0 {
					m.blackTime = 0
					m.state.IsTimeOut = true
				}
			}
		} else {
			if m.whiteTime > 0 {
				m.whiteTime -= time.Second
				if m.whiteTime <= 0 {
					m.whiteTime = 0
					m.state.IsTimeOut = true
				}
			}
		}
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg {
			return clockTickMsg(t)
		})
	case timer.TimeoutMsg:
		m.state.IsTimeOut = true

	}
	return m, cmd
}

// helper switch timer
func (m *GameModel) switchPlayer() tea.Cmd {
	switch m.player {
	case whitePlayer:
		m.player = blackPlayer
		// m.blackTimer.Stop()
		return m.blackTimer.Init()

	case blackPlayer:
		m.player = whitePlayer
		return m.whiteTimer.Init()
	}

	return nil
}

// back to menu
type BackToMenu struct{}

func (m *GameModel) GetBoard() [8][8]string {
	return m.state.InitBoard()
}

func (m *GameModel) GetPlayGame() func([8][8]string, string) ([8][8]string, string, error, bool) {
	return m.state.PlayGameTUI
}

func (m *GameModel) LeaveRoom() {
	if m.online && m.room != nil && m.player2 != nil {
		m.room.Leave(m.player2)
	}
}
