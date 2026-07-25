package theme

type Theme struct {
	Name	   string		 `yaml:"name"`
	Background Background 	 `yaml:"background"`
	Accent	   string		 `yaml:"accent"`
	Text	   TextColors 	 `yaml:"text"`
	Font	   FontConfig	 `yaml:"font"`
	Radius	   int		 	 `yaml:"radius"`
	Shadow	   Shadow	 	 `yaml:"shadow"`
	Spacing    Spacing	 	 `yaml:"spacing"`
}

type Background struct {
	Gradient []string `yaml:"gradient"`
}

type TextColors struct {
	Primary string `yaml:"primary"`
	Secondary string `yaml:"secondary"`
}

type FontConfig struct {
	Heading string `yaml:"heading"`
	Body string `yaml:"body"`
}

type Shadow struct {
	Blur int `yaml:"blur"`
	Opacity float64 `yaml:"opacity"`
}

type Spacing struct {
	Large int `yaml:"large"`
	Medium int `yamol:"medium"`
	Small int `yaml:"small"`
}