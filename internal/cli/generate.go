package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/swastik2828/socialcanvas/internal/models"
	"github.com/swastik2828/socialcanvas/internal/render"
)

var (
	title 		string
	subtitle 	string
	author 		string
	template 	string
	theme 		string
	logo 		string
	background 	string
	output 		string
)

var generateCmd = &cobra.Command{
	Use: "generate",
	Short: "Generate a social media graphic",
	Run: func(cmd *cobra.Command, args []string) {
		if title == "" {
			fmt.Println("Error: Missing required flags: --title")
			return
		}

		tpl, err := models.GetTemplate(template)
		if err != nil {
			fmt.Printf("Error: %v\n",err)
			os.Exit(1)
		}

		thm, err := models.GetTheme(theme)
		if err != nil {
			fmt.Printf("Error: %v\n",err)
			os.Exit(1)
		}

		outDir := filepath.Dir(output)
		if err := os.MkdirAll(outDir, 0755); err != nil {
			fmt.Printf("Error creting output directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Generating %s graphic to %s... \n", template, output)

		options := render.RenderOptions{
			Title: title,
			Subtitle: subtitle,
			Author: author,
			Template: tpl,
			Theme: thm,
			Logo: logo,
			Background: background,
			Output: output,
		}
		if err := render.GenerateImage(options); err != nil {
			fmt.Printf("Failed to generate image: %v\n", err)
			os.Exit(1)
		}

		if err := render.GenerateImage(options); err != nil {
			fmt.Printf("Failed to generate image: %v\n", err)
			os.Exit(1)
		}

		// Get absolute path so you know exactly where it saved
		absPath, _ := filepath.Abs(output)
		fmt.Printf("✅ Success! Image generated perfectly at:\n-> %s\n", absPath)
	},
}

func init() {
		generateCmd.Flags().StringVarP(&title, "title", "t", "", "Title of the post(required)")
		generateCmd.Flags().StringVarP(&subtitle, "subtitle", "s", "", "Subtitle of the post")
		generateCmd.Flags().StringVarP(&author, "author", "a", "", "Author name")
		generateCmd.Flags().StringVar(&template, "template", "", "Template type: linkedin, instagram, twitter, youtube (required)")
		generateCmd.Flags().StringVar(&theme, "theme", "dark", "Theme: dark, light, purple, gradient")
		generateCmd.Flags().StringVar(&logo, "logo", "", "Path to logo file")
		generateCmd.Flags().StringVar(&background, "background", "", "Path to custom background image")
		generateCmd.Flags().StringVarP(&output, "output", "o", "output/post.png", "Output file path")

		generateCmd.MarkFlagRequired("title")
		generateCmd.MarkFlagRequired("template")

}