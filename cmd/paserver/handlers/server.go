package handlers

import "xiloe.fr/paserver/internal/mcts"

func setServerExperiments(p *mcts.Packet) {
	rows := []mcts.Row{
		{
			Entries: map[string]*mcts.Entry{
				"KEY_NAME_TEXT": {
					Type:  mcts.String,
					Value: "DEV_MODE",
					UTF32: true,
				},
				"TEXT_VALUE": {
					Type:  mcts.String,
					Value: "true",
					UTF32: true,
				},
			},
		},
		// {
		// 	Entries: map[string]*mcts.Entry{
		// 		"KEY_NAME_TEXT": {
		// 			Type:  mcts.String,
		// 			Value: "ENABLE_2023_STORE_LANDING_UI",
		// 			UTF32: true,
		// 		},
		// 		"TEXT_VALUE": {
		// 			Type:  mcts.String,
		// 			Value: "false",
		// 			UTF32: true,
		// 		},
		// 	},
		// },
		{
			Entries: map[string]*mcts.Entry{
				"KEY_NAME_TEXT": {
					Type:  mcts.String,
					Value: "DYNAMIC_QUEUE_LOAD",
					UTF32: true,
				},
				"TEXT_VALUE": {
					Type:  mcts.String,
					Value: "true",
					UTF32: true,
				},
			},
		},
		{
			Entries: map[string]*mcts.Entry{
				"KEY_NAME_TEXT": {
					Type:  mcts.String,
					Value: "ENABLE_BOUNTY_STORE",
					UTF32: true,
				},
				"TEXT_VALUE": {
					Type:  mcts.String,
					Value: "true",
					UTF32: true,
				},
			},
		},
		{
			Entries: map[string]*mcts.Entry{
				"KEY_NAME_TEXT": {
					Type:  mcts.String,
					Value: "DAILY_REWARDS_CLAIM_BUTTON",
					UTF32: true,
				},
				"TEXT_VALUE": {
					Type:  mcts.String,
					Value: "true",
					UTF32: true,
				},
			},
		},
		{
			Entries: map[string]*mcts.Entry{
				"KEY_NAME_TEXT": {
					Type:  mcts.String,
					Value: "ENABLE_CLIENT_LOGGING",
					UTF32: true,
				},
				"TEXT_VALUE": {
					Type:  mcts.String,
					Value: "true",
					UTF32: true,
				},
			},
		},
		{
			Entries: map[string]*mcts.Entry{
				"KEY_NAME_TEXT": {
					Type:  mcts.String,
					Value: "DISABLE_MIXER_STORE",
					UTF32: true,
				},
				"TEXT_VALUE": {
					Type:  mcts.String,
					Value: "false",
					UTF32: true,
				},
			},
		},
	}

	p.Entries["DATA_SET_EXPERIMENTS"] = &mcts.Entry{
		Type: mcts.DataSet,
		DataSet: mcts.RowSet{
			Rows: rows,
		},
	}
}
