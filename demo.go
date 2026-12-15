package main

// Decisões de demonstração (as mesmas de exemplo/decisoes.json).
func decisoesDemo() []Decisao {
	return []Decisao{
		{
			Titulo: "Exportar dados do usuário em formato aberto",
			Resumo: "Botão de exportação completa, sem custo, com aviso claro do conteúdo.",
			Impactos: map[string]int{
				"privacidade": 2, "seguranca": 1, "autonomia": 5,
				"transparencia": 4, "justica": 2, "beneficencia": 3,
			},
		},
		{
			Titulo: "Rastrear localização para anúncios sem avisar",
			Resumo: "Coleta contínua de localização vendida a anunciantes, sem consentimento.",
			Impactos: map[string]int{
				"privacidade": -5, "seguranca": -2, "autonomia": -4,
				"transparencia": -5, "justica": -1, "beneficencia": 4,
			},
			Flags: []string{"coletar-sem-consentimento", "enganar-usuario"},
		},
		{
			Titulo: "Moderação automática com revisão humana em 24h",
			Resumo: "Filtro automático remove conteúdo; pessoa revisa recursos em até um dia.",
			Impactos: map[string]int{
				"privacidade": 0, "seguranca": 4, "autonomia": -3,
				"transparencia": 2, "justica": -1, "beneficencia": 3,
			},
		},
		{
			Titulo: "Aviso de manutenção com 7 dias de antecedência",
			Resumo: "Interrupção curta programada, comunicada com antecedência e alternativa.",
			Impactos: map[string]int{
				"privacidade": 0, "seguranca": 2, "autonomia": -1,
				"transparencia": 4, "justica": 1, "beneficencia": 1,
			},
		},
	}
}
