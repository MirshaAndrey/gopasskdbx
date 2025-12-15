package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
	"github.com/tobischo/gokeepasslib/v3"
	"github.com/tobischo/gokeepasslib/v3/wrappers"
	"golang.org/x/term"
)

const dbFilename = "mypasswordsdatabase.kdbx"

func main() {
	var rootCmd = &cobra.Command{
		Use:   "gopasskdbx",
		Short: "Менеджер паролей на Go",
	}

	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(listCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Показать список всех сохраненных записей",
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Открываем базу
		db, file := loadAndUnlockDB()
		defer file.Close()

		fmt.Println("\n--- Ваши сохраненные пароли ---")

		// 2. Проверяем, есть ли записи
		entries := db.Content.Root.Groups[0].Entries
		if len(entries) == 0 {
			fmt.Println("База пуста.")
			return
		}

		// 3. Выводим таблицу
		fmt.Printf("%-20s | %-20s\n", "СЕРВИС", "ЛОГИН")
		fmt.Println(strings.Repeat("-", 45))

		for _, entry := range entries {
			title := entry.GetTitle()
			username := entry.GetContent("UserName") // Получаем логин

			fmt.Printf("%-20s | %-20s\n", title, username)
		}
		fmt.Println(strings.Repeat("-", 45))
		fmt.Println("Используйте 'gopass get <Название>', чтобы скопировать пароль.")
	},
}

// --- КОМАНДА: create ---
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Создать новую базу паролей",
	Run: func(cmd *cobra.Command, args []string) {
		if _, err := os.Stat(dbFilename); err == nil {
			log.Fatalf("Файл %s уже существует.", dbFilename)
		}

		fmt.Print("Придумайте мастер-пароль: ")
		password := readPassword()
		fmt.Println()

		file, err := os.Create(dbFilename)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		db := gokeepasslib.NewDatabase()
		db.Credentials = gokeepasslib.NewPasswordCredentials(string(password))

		rootGroup := gokeepasslib.NewGroup()
		rootGroup.Name = "Root"
		db.Content.Root.Groups = append(db.Content.Root.Groups, rootGroup)

		db.LockProtectedEntries()
		encoder := gokeepasslib.NewEncoder(file)
		if err := encoder.Encode(db); err != nil {
			log.Fatal("Ошибка сохранения:", err)
		}

		fmt.Printf("База %s успешно создана!\n", dbFilename)
	},
}

// --- КОМАНДА: ADD ---
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Добавить новый пароль",
	Run: func(cmd *cobra.Command, args []string) {
		db, file := loadAndUnlockDB()
		defer file.Close()

		fmt.Print("Название сервиса (Title): ")
		var title string
		fmt.Scanln(&title)

		fmt.Print("Логин/Username: ")
		var username string
		fmt.Scanln(&username)

		fmt.Print("Пароль: ")
		pass := readPassword()
		fmt.Println()

		entry := gokeepasslib.NewEntry()
		entry.Values = append(entry.Values, mkValue("Title", title))
		entry.Values = append(entry.Values, mkValue("UserName", username))
		entry.Values = append(entry.Values, mkProtectedValue("Password", string(pass)))

		db.Content.Root.Groups[0].Entries = append(db.Content.Root.Groups[0].Entries, entry)

		file.Truncate(0)
		file.Seek(0, 0)

		db.LockProtectedEntries()
		if err := gokeepasslib.NewEncoder(file).Encode(db); err != nil {
			log.Fatal("Ошибка сохранения:", err)
		}

		fmt.Println("Запись успешно добавлена!")
	},
}

// --- КОМАНДА: GET ---
var getCmd = &cobra.Command{
	Use:   "get [название]",
	Short: "Найти пароль и скопировать в буфер",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		searchQuery := args[0]
		db, file := loadAndUnlockDB()
		defer file.Close()

		found := false
		for _, entry := range db.Content.Root.Groups[0].Entries {
			if strings.EqualFold(entry.GetTitle(), searchQuery) {
				pass := entry.GetPassword()

				if err := clipboard.WriteAll(pass); err != nil {
					log.Fatal("Ошибка буфера обмена:", err)
				}
				fmt.Printf("Пароль для '%s' скопирован! (Буфер очистится через 15 сек)\n", entry.GetTitle())
				found = true

				time.Sleep(15 * time.Second)
				clipboard.WriteAll("")
				fmt.Println("Буфер очищен.")
				break
			}
		}

		if !found {
			log.Fatalf("Запись '%s' не найдена.", searchQuery)
		}
	},
}

// --- ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ---

func loadAndUnlockDB() (*gokeepasslib.Database, *os.File) {
	file, err := os.OpenFile(dbFilename, os.O_RDWR, 0644)
	if err != nil {
		log.Fatalf("Файл %s не найден. Запустите 'create'.", dbFilename)
	}

	fmt.Print("Введите мастер-пароль: ")
	password := readPassword()
	fmt.Println()

	db := gokeepasslib.NewDatabase()
	db.Credentials = gokeepasslib.NewPasswordCredentials(string(password))

	if err := gokeepasslib.NewDecoder(file).Decode(db); err != nil {
		log.Fatal("Ошибка доступа: неверный пароль или поврежден файл.")
	}

	db.UnlockProtectedEntries()
	return db, file
}

func readPassword() []byte {
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		log.Fatal("Ошибка ввода пароля:", err)
	}
	return bytePassword
}

func mkValue(key, value string) gokeepasslib.ValueData {
	return gokeepasslib.ValueData{Key: key, Value: gokeepasslib.V{Content: value}}
}

func mkProtectedValue(key, value string) gokeepasslib.ValueData {
	return gokeepasslib.ValueData{
		Key: key,
		Value: gokeepasslib.V{
			Content:   value,
			Protected: wrappers.BoolWrapper{Bool: true},
		},
	}
}
