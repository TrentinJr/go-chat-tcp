# GoChat TCP 🚀

Um servidor de chat multiusuário baseado no protocolo TCP puro, desenvolvido em Go para a disciplina de Engenharia de Software. O projeto utiliza conceitos avançados de sistemas distribuídos e concorrência, como **Goroutines** para gerenciar conexões simultâneas e **Channels** para a distribuição de mensagens (*broadcast*).

---

## 📌 Arquitetura do Projeto

O sistema é dividido em duas partes independentes:
1. **Servidor:** Escuta na porta `:9000`, aceita conexões de múltiplos clientes concorrentemente e gerencia um canal centralizado para espalhar as mensagens recebidas para todos os usuários ativos.
2. **Cliente:** Conecta-se ao servidor, cria uma rotina em segundo plano para escutar mensagens da rede e envia as mensagens digitadas pelo usuário no terminal.

```text
                  ┌─────────────────────────┐
                  │    Servidor (Port 9000) │
                  └────────────┬────────────┘
                               │ (Broadcast via Channels)
         ┌─────────────────────┼─────────────────────┐
         ▼                     ▼                     ▼
┌─────────────────┐   ┌─────────────────┐   ┌─────────────────┐
│ Cliente 1 (João)│   │Cliente 2 (Maria)│   │ Cliente 3 (Postman)
└─────────────────┘   └─────────────────┘   └─────────────────┘