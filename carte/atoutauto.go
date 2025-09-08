package carte

import "Tarot_Go_Server/common"

/*
Petit non encore joué
*/
func petit_dispo(cl *common.Client, jr int) bool {
	if cl.Memo[jr].Atout[0] == HAS {
		return false
	}
	for j := 0; j < 4; j++ {
		if cl.Memo[j].Atout[0] == HAS {
			return true
		}
	}
	return false
}
