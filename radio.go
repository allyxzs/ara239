package main

// Núcleo do ARA 239 — Rádio Comunitária: grade de programação, locução
// e participação local, 100% local. Detecta conflitos e buracos na
// grade, diz o que está no ar e o que vem depois, soma minutos por
// locutor e modera a fila de recados dos ouvintes (telefone mascarado,
// link e ofensa sinalizados). Nada é transmitido nem enviado: a
// emissora e o streaming são do usuário, onde ele escolher.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	versao = "1.0.0"
	agente = "ara239"
	porta  = 2390
)

type Programa struct {
	Nome         string `json:"nome"`
	Locutor      string `json:"locutor"`
	Inicio       string `json:"inicio"` // "HH:MM"
	Fim          string `json:"fim"`
	Participacao bool   `json:"participacao"`
}

type Recado struct {
	Ouvinte string `json:"ouvinte"`
	Texto   string `json:"texto"`
}

type Entrada struct {
	Emissora  string     `json:"emissora"`
	Agora     string     `json:"agora"` // "HH:MM"
	Programas []Programa `json:"programas"`
	Recados   []Recado   `json:"recados"`
}

type ProgramaGrade struct {
	Nome         string `json:"nome"`
	Locutor      string `json:"locutor"`
	Inicio       string `json:"inicio"`
	Fim          string `json:"fim"`
	Minutos      int    `json:"minutos"`
	Participacao bool   `json:"participacao"`
	Estado       string `json:"estado"` // no ar | encerrado | a seguir
}

type RecadoModerado struct {
	Ouvinte  string   `json:"ouvinte"`
	Texto    string   `json:"texto"`
	Alertas  []string `json:"alertas"`
	Liberado bool     `json:"liberado"`
}

type Resultado struct {
	Agente         string           `json:"agente"`
	Emissora       string           `json:"emissora"`
	Agora          string           `json:"agora"`
	Grade          []ProgramaGrade  `json:"grade"`
	NoAr           string           `json:"no_ar"`
	Proximo        string           `json:"proximo"`
	Conflitos      []string         `json:"conflitos"`
	Buracos        []string         `json:"buracos"`
	MinutosLocutor []MinutosLocutor `json:"minutos_por_locutor"`
	HorasNoAr      float64          `json:"horas_no_ar"`
	Recados        []RecadoModerado `json:"recados"`
	Ressalva       string           `json:"ressalva"`
}

type MinutosLocutor struct {
	Locutor string `json:"locutor"`
	Minutos int    `json:"minutos"`
}

func minutos(hhmm string) (int, error) {
	var h, m int
	if _, err := fmt.Sscanf(hhmm, "%d:%d", &h, &m); err != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("horário inválido: %q (use HH:MM)", hhmm)
	}
	return h*60 + m, nil
}

func hhmm(total int) string {
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

var (
	reEmail    = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	reTelefone = regexp.MustCompile(`(?:\(?\d{2}\)?\s?)?9?\d{4}[-.\s]?\d{4}`)
	reLink     = regexp.MustCompile(`(?i)(https?://|www\.)\S+`)
	reSegredo  = regexp.MustCompile(`(?i)\b(token|senha|api[_-]?key)\s*[:=]\s*\S+`)
)

var ofensas = []string{"idiota", "burro", "vagabundo", "canalha", "ladrao", "ladrão"}

// Mascarar esconde e-mail, telefone e segredo; nunca ecoa por inteiro.
func Mascarar(texto string) string {
	texto = reSegredo.ReplaceAllString(texto, "$1=•••")
	texto = reEmail.ReplaceAllStringFunc(texto, func(e string) string {
		partes := strings.SplitN(e, "@", 2)
		return string([]rune(partes[0])[0]) + "•••@" + partes[1]
	})
	texto = reTelefone.ReplaceAllStringFunc(texto, func(t string) string {
		digitos := 0
		for _, c := range t {
			if c >= '0' && c <= '9' {
				digitos++
			}
		}
		if digitos < 10 {
			return t
		}
		return "•••" + t[len(t)-2:]
	})
	return texto
}

func moderar(r Recado) RecadoModerado {
	plano := strings.ToLower(r.Texto)
	alertas := []string{}
	if reLink.MatchString(r.Texto) {
		alertas = append(alertas, "contém link — conferir antes de ler no ar")
	}
	for _, ofensa := range ofensas {
		if strings.Contains(plano, ofensa) {
			alertas = append(alertas, "contém ofensa ("+ofensa+") — não ler no ar")
			break
		}
	}
	if Mascarar(r.Texto) != r.Texto {
		alertas = append(alertas, "contém contato/segredo — mascarado na exibição")
	}
	if len([]rune(r.Texto)) > 280 {
		alertas = append(alertas, "recado longo demais para ler no ar (>280 caracteres)")
	}
	return RecadoModerado{
		Ouvinte: Mascarar(r.Ouvinte), Texto: Mascarar(r.Texto),
		Alertas: alertas, Liberado: len(alertas) == 0,
	}
}

// Analisar monta a grade ordenada, conflitos, buracos e participação.
func Analisar(entrada Entrada) (Resultado, error) {
	agora, err := minutos(entrada.Agora)
	if err != nil {
		return Resultado{}, err
	}
	type faixa struct {
		prog        Programa
		inicio, fim int
	}
	faixas := make([]faixa, 0, len(entrada.Programas))
	for _, p := range entrada.Programas {
		inicio, err := minutos(p.Inicio)
		if err != nil {
			return Resultado{}, err
		}
		fim, err := minutos(p.Fim)
		if err != nil {
			return Resultado{}, err
		}
		if fim <= inicio {
			return Resultado{}, fmt.Errorf("programa %q termina antes de começar (%s–%s)", p.Nome, p.Inicio, p.Fim)
		}
		faixas = append(faixas, faixa{p, inicio, fim})
	}
	sort.Slice(faixas, func(i, j int) bool { return faixas[i].inicio < faixas[j].inicio })

	res := Resultado{
		Agente: agente, Emissora: Mascarar(entrada.Emissora), Agora: entrada.Agora,
		Conflitos: []string{}, Buracos: []string{}, Recados: []RecadoModerado{},
		Ressalva: "Grade e participação locais: confira a outorga/licença da emissora comunitária e os direitos das músicas tocadas; recado de ouvinte só vai ao ar com moderação.",
	}
	porLocutor := map[string]int{}
	totalMinutos := 0
	for i, f := range faixas {
		estado := "a seguir"
		if agora >= f.inicio && agora < f.fim {
			estado = "no ar"
			res.NoAr = f.prog.Nome
		} else if agora >= f.fim {
			estado = "encerrado"
		} else if res.Proximo == "" {
			res.Proximo = fmt.Sprintf("%s às %s", f.prog.Nome, f.prog.Inicio)
		}
		res.Grade = append(res.Grade, ProgramaGrade{
			Nome: Mascarar(f.prog.Nome), Locutor: Mascarar(f.prog.Locutor),
			Inicio: f.prog.Inicio, Fim: f.prog.Fim, Minutos: f.fim - f.inicio,
			Participacao: f.prog.Participacao, Estado: estado,
		})
		porLocutor[f.prog.Locutor] += f.fim - f.inicio
		totalMinutos += f.fim - f.inicio
		if i > 0 {
			anterior := faixas[i-1]
			if f.inicio < anterior.fim {
				res.Conflitos = append(res.Conflitos, fmt.Sprintf(
					"%q (%s–%s) sobrepõe %q (%s–%s)", f.prog.Nome, f.prog.Inicio, f.prog.Fim,
					anterior.prog.Nome, anterior.prog.Inicio, anterior.prog.Fim))
			} else if f.inicio > anterior.fim {
				res.Buracos = append(res.Buracos, fmt.Sprintf(
					"%s–%s sem programa (%d min) — vinheta, reprise ou novo programa",
					hhmm(anterior.fim), hhmm(f.inicio), f.inicio-anterior.fim))
			}
		}
	}
	if res.NoAr == "" {
		res.NoAr = "nenhum programa no ar neste horário"
	}
	if res.Proximo == "" {
		res.Proximo = "nenhum programa depois deste horário"
	}
	for locutor, mins := range porLocutor {
		res.MinutosLocutor = append(res.MinutosLocutor, MinutosLocutor{Mascarar(locutor), mins})
	}
	sort.Slice(res.MinutosLocutor, func(i, j int) bool {
		if res.MinutosLocutor[i].Minutos != res.MinutosLocutor[j].Minutos {
			return res.MinutosLocutor[i].Minutos > res.MinutosLocutor[j].Minutos
		}
		return res.MinutosLocutor[i].Locutor < res.MinutosLocutor[j].Locutor
	})
	res.HorasNoAr = float64(totalMinutos) / 60
	for _, r := range entrada.Recados {
		res.Recados = append(res.Recados, moderar(r))
	}
	return res, nil
}

func Demo() Resultado {
	res, err := Analisar(Entrada{
		Emissora: "Rádio Voz do Bairro FM 87,9 (fictícia)",
		Agora:    "10:20",
		Programas: []Programa{
			{"Bom Dia, Bairro", "Dona Cida", "06:00", "08:00", true},
			{"Jornal da Manhã", "Rafael Prado", "08:00", "09:00", false},
			{"Manhã de Música", "Lúcia Mendes", "09:00", "11:00", true},
			{"Almoço com Viola", "Seu Zé", "11:30", "13:00", true},
			{"Tarde Jovem", "Bia Santos", "13:00", "15:00", true},
			{"Esporte Local", "Rafael Prado", "15:00", "16:00", true},
			{"Noite de Seresta", "Dona Cida", "19:00", "21:00", false},
		},
		Recados: []Recado{
			{"Maria do Jardim Aurora", "Manda um abraço para a turma da feira de domingo!"},
			{"Ouvinte anonimo", "Meu telefone é (11) 98765-4321, me liga para o sorteio"},
			{"Carlos", "Acesse www.exemplo-spam.com e ganhe prêmio"},
			{"Ana Paula", "Pedido de música: toca aquela moda antiga do almoço com viola, por favor."},
		},
	})
	if err != nil {
		panic(err)
	}
	return res
}

func Resumo(r Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · agora %s\n", r.Emissora, r.Agora)
	fmt.Fprintf(&b, "No ar: %s · Próximo: %s\n", r.NoAr, r.Proximo)
	b.WriteString("Grade:\n")
	for _, p := range r.Grade {
		sinal := "·"
		if p.Estado == "no ar" {
			sinal = "●"
		}
		participa := ""
		if p.Participacao {
			participa = " · participação do ouvinte"
		}
		fmt.Fprintf(&b, "  %s %s–%s %s (%s, %d min%s) [%s]\n",
			sinal, p.Inicio, p.Fim, p.Nome, p.Locutor, p.Minutos, participa, p.Estado)
	}
	if len(r.Conflitos) == 0 {
		b.WriteString("Conflitos: nenhum\n")
	} else {
		b.WriteString("Conflitos:\n")
		for _, c := range r.Conflitos {
			fmt.Fprintf(&b, "  ⚠ %s\n", c)
		}
	}
	if len(r.Buracos) == 0 {
		b.WriteString("Buracos na grade: nenhum\n")
	} else {
		b.WriteString("Buracos na grade:\n")
		for _, buraco := range r.Buracos {
			fmt.Fprintf(&b, "  ○ %s\n", buraco)
		}
	}
	fmt.Fprintf(&b, "Horas de programação: %.1f h\n", r.HorasNoAr)
	b.WriteString("Minutos por locutor: ")
	partes := []string{}
	for _, m := range r.MinutosLocutor {
		partes = append(partes, fmt.Sprintf("%s %d", m.Locutor, m.Minutos))
	}
	b.WriteString(strings.Join(partes, " · ") + "\n")
	b.WriteString("Recados dos ouvintes (moderados):\n")
	for _, recado := range r.Recados {
		estado := "liberado"
		if !recado.Liberado {
			estado = "segurar: " + strings.Join(recado.Alertas, "; ")
		}
		fmt.Fprintf(&b, "  [%s] %s: %s\n", estado, recado.Ouvinte, recado.Texto)
	}
	fmt.Fprintf(&b, "Ressalva: %s\n", r.Ressalva)
	return b.String()
}
