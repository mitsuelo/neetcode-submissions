func isValidSudoku(board [][]byte) bool {
	// провекрка каждой строки
	for row := 0; row < 9; row++ {
		seen := make(map[byte]bool)
		// проход по каждому элементу строки row
		for i := 0; i < 9; i++ {
			// если встречаем точку то пропускаем и идем дальше
			if board[row][i] == '.' {
				continue
			}
			// если элемент есть в seen то false
			if seen[board[row][i]] {
				return false
			}
			// если нет то ture
			seen[board[row][i]] = true
		}
	}

	// проверка каждого столбца
	for col := 0; col < 9; col++ {
		seen := make(map[byte]bool)
		// проходимся по каждому элементу столбца
		for i := 0; i < 9; i++ {
			if board[i][col] == '.' {
				continue
			}
			// если такой элемент уже существует в seen
			if seen[board[i][col]] {
				return false
			}
			// если нет то true
			seen[board[i][col]] = true
		}
	}

	// проверка каждой секции 3 на 3
	// нумеруем каждый квадрат их всего 9
	for square := 0; square < 9; square++ {
		seen := make(map[byte]bool)
		// локальные координаты внутри квадрата
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				// перевод каждого квадрата в координаты доски
				row := (square / 3) * 3 + i
				col := (square % 3) * 3 + j
				if board[row][col] == '.' {
					continue
				}
				if seen[board[row][col]] {
					return false
				}
				seen[board[row][col]] = true
			}
		}
	}
	return true
}
