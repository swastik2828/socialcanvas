package cli

import (
	"fmt"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "Socialcanvas",
	Short: "A CLI tool to generate professional social media graphics",
	Long: `SocialCanvas CLI generates fast, dependency-free graphics for LinkedIn, Instagram, Twitter/X, and YouTube.`,
}

var versionCmd = &cobra.Command{
	Use: "version",
	Short: "Print the version number of SocialCanvas CLI",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("SocialCanvas CLI v0.1.0")
	},
}

var templatesCmd = &cobra.Command{
	Use: "templates",
	Short: "List available templates and themes",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Available Templates: Instagram, Linkedin, Twitter/X, Youtube")
		fmt.Println("Available Themes: Dark, Light, Purple, Gradient")
	},
}

func Execute() error {
	rootCmd.AddCommand(versionCmd, templatesCmd, generateCmd)
	return rootCmd.Execute()
}