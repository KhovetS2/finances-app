# Sistema de Gestão Financeira Local

Este projeto é um sistema web ultra-rápido, reativo e otimizado para gestão pessoal ou empresarial de finanças, cartões de crédito e faturas.

## 🛠️ Stack Tecnológico

A aplicação foi construída visando simplicidade de deploy local e performance extrema:
*   **Golang**: Como linguagem de backend robusta e rápida.
*   **Templ**: Ferramenta de templating type-safe em Go.
*   **HTMX**: Padrão de hipertexto para interações dinâmicas e atualizações parciais de tela (SPA-like sem JS complexo).
*   **AlpineJS**: Para interações cliente responsivas leves (ex: ocultar/exibir seções do dropdown no formulário de contas).
*   **TailwindCSS**: Para um design moderno e flexível.
*   **GORM**: ORM interativo ligando o Go.
*   **SQLite**: Banco de dados embarcado e sem setup adicional.

---

## 💼 Regras de Negócio e Casos de Uso

A espinha dorsal das operações recai sobre a separação estrita de comportamento entre **Contas Bancárias Comuns** e **Cartões de Crédito**.

### 1. Contas e Cartões
*   **Contas Correntes/Dinheiro (`checking`, `cash`)**: Possuem **Saldo Real** (`CurrentBalance`). Todo lançamento de entrada aumenta e toda saída diminui o saldo em tempo real.
*   **Cartão de Crédito (`credit_card`)**: Trabalham pautados em **Limites**. Possuem o Limite Total (`CreditLimitTotal`) e o Crédito Utilizado (`CreditUsed`).
*   A criação e conversão de contas acontece no painel **`/accounts`**.

### 2. Compras e Centralização (Unified Service)
*   **Compra a Vista (Débito/PIX)**: Reduz o Saldo Real da conta instantaneamente sem afetar limites do usuário.
*   **Compra no Crédito à Vista**: Aumenta o Limite Utilizado (`CreditUsed`) do cartão de crédito selecionado e lança esse valor exato diretamente na fatura do mês de fechamento/competência vigente daquele cartão. As regras de Data de Fechamento baseiam-se sempre na **Data da Compra**, uma vez que Compras não exibem Competências Mês/Ano avulsas.
*   **Compra Parcelada**: Ao selecionar o número de parcelas, o sistema não abate o saldo real; em vez disso, lança os "Items" proporcionais (as fatias do valor) nas faturas mensais ativas futuras do cartão, comprometendo o Limite Utilizado. O mês e ano base (First Invoice) é inferido pela **Data da Compra**.
*   **Itens de Compra (Carrinho)**: Toda *Compra* (tanto a débito quanto crédito) permite vincular internamente e opcionalmente uma lista de múltiplos Produtos formadores de preço (rastreando sua quantidade e preço histórico isolado).
*   **Visão Detalhada (`GET /transactions/{id}`)**: Sendo uma entidade vasta (transação + parcela + itens do carrinho), a navegação principal leva agora para uma Visão Detalhada que condensa o recibo absoluto e a árvore de impactos em vez de abrir edição crua.
*   **Edição/Alteração em Compras de Crédito (Deep Cascade)**: A aplicação implementa refatoração em cascata. Caso a data, o valor ou o cartão de uma compra parcelada (ou à vista no crédito) seja editado, o sistema instantaneamente desfará as realocações de faturas passadas e recriará inteligentemente a árvore de parcelas no momento competente à nova regra submetida. Da mesma forma, excluir ou atualizar lançamentos bancários normais (Despesas/Receitas) revertem instantaneamente os caixas bancários vinculados.
*   **Regras de Recorrência (Idempotência)**: Para contas recorrentes (Ex: Internet, Aluguel), ao acionar o processamento de regras ativas pelo mês vigente, o sistema verifica a existência primária da despesa antes de duplicá-la. Isso blinda o banco de duplicações indevidas.

### 3. Fechamento e Faturas
*   O processamento é feito por `CreditCardInvoice`.
*   O Painel de Faturas (em **`/invoices`**) é responsável por listar a saúde parcial de cada competência, possibilitando um detalhamento (Acessando o botão "Visualizar") de todos os itens vinculáveis.
*   O ato de pagar a fatura subtrai o Saldo Real da Conta Origem (Debitante) e libera a parcela correspondente do `CreditUsed`, restaurando o limite para gasto sem onerar duplamente as despesas do mês no dashboard.

### 4. Categorias e Visão Geral (Dashboard)
O fluxo visual resume toda sua integridade. O painel Inicial sumariza:
- Todas as despesas e receitas isoladas pela competência atual.
- Soma universal do saldo remanescente que não está "no vermelho" (Contas de Dinheiro vivo / Corrente).
- Utilização pontual dos cartões, protegendo contra estourar do limite global.

---

## 🗺️ Mapa da Interface e Jornada do Usuário

A aplicação é segmentada lateralmente em grandes blocos. Cada submenu é um CRUD unificado listando as entidades criadas, contando com o botão primário "Novo XYZ" no canto. Apenas as regras singulares estão mapeadas abaixo:

### Painel Principal (Dashboard)
- **Caminho**: Menu Lateral > `Dashboard` (`/`)
- **Ações Disponíveis**: Um seletor de Ano/Mês no rodapé ou cabeçalho que recompila o dashboard inteiro.
- **Resultado Esperado**: O sistema renderiza os "Cards" estáticos recapitulando: 
  1. Saldo Acumulado de todas as contas não-crédito.
  2. Crédito Usado (soma de faturas em aberto e em processamento).
  3. Receitas e Despesas isoladas no mês selecionado.

### Módulo Cadastros 
1. **Pessoas (`/managed-persons`)**: 
   - *Ações*: Permite cadastrar múltiplas pessoas para o sistema particionar dono da despesa/conta.
2. **Contas (`/accounts`)**:
   - *Ações*: Criar contas reais (Corrente, Dinheiro, Poupança). Não se criam "Cartões" aqui. O sistema emite um alerta instruindo o usuário.
   - *Resultado Esperado*: Saldos injetados aqui compõem a métrica "Saldo Original" do sistema.
3. **Cartões (`/cards`)**:
   - *Ações*: Cria um cartão alocando Limite, Dia de Vencimento e Fechamento.
   - *Resultado Esperado*: Nasce um instrumento isolado. O limite cadastrado aqui passa a ser o Teto Disponível do usuário em momento de compra de crédito.

### Módulo Transações (Coração)
1. **Lançamentos (`/transactions`)**:
   - *Caminho da Jornada*: O usuário clica em "Novo Lançamento". A tela se adapta *dinamicamente*.
   - *Opções*: Se "Receita/Despesa/Transferência" forem selecionados, a seleção cobra a Conta Bancária base. Se "Compra" for selecionado, os seletores de Ano/Mês são ocultados e a UI pede "Forma de Pagamento".
   - *Caminho Alternativo*: Se Forma de Pag. = "Cartão de Crédito", a UI exibe o Seletor de Cartões (com link rápido de criação) e Pede as Parcelas.
   - *Carrinho (Opcional)*: Sendo do tipo compra, a interface lista reativamente usando *Alpine.js* e arrays as caixas permitindo acrescentar produtos.
   - *Resultado Esperado*: Ao salvar, o `UnifiedService` rege a magia. Compras reduzem saldo à vista, ou consomem limite e criam Faturas no futuro e associam produtos listados nos nós históricos subjacentes em cascata.
1b. **Visualização Detalhada**:
   - A lista apontará para "Detalhes". Aqui se reúnem a tabela de rateio dos produtos consumidos, valores fiscais e opções diretas de Edição Completa ou Deleção.
2. **Recorrências (`/recurring-rules`)**:
   - *Caminho da Jornada*: Cadastra-se uma regra de Despesa. Ex: Internet | R$ 120 | Mensal.
   - *Ações (Mágica)*: Na lista global de regras, há um painel **Processar Mês**. O usuário digita "3/2026" e clica processar.
   - *Resultado Esperado*: O sistema varre as regras ativas, *checa a idempotência* (se já não lançou no mês 3), e lança uma `FinancialTransaction` Pendente nas finanças mensais.
3. **Faturas (`/invoices`)**:
   - *Caminho da Jornada*: Clicando numa fatura listada e gerada pelo sistema de Compras acima.
   - *Ações*: Ver todos os itens esmiuçados ou "Pagar Fatura".
   - *Resultado Esperado*: Ao pagar a Fatura via caixa bancário, a aplicação reduz o *Saldo Em Dinheiro*, gera um "Recibo/Transação de Pagamento de Fatura" na Listagem de Lançamentos e restaura o Limite devolvendo paz ao titular do Cartão.

---

## 🚀 Como Rodar Localmente

1. **Pré-Requisitos**: 
   - [Golang](https://go.dev/) (1.21+)
   - `templ` (instalado via `go install github.com/a-h/templ/cmd/templ@latest`)
   - `tailwindcss` (local ou npx)

2. **Iniciando a plicação em Modo de Desenvolvimento**:
   Para atualizar CSS pelo Tailwind e o Go, basta executar o Make se dispuser do comando dev ou seguir a compilação:

   ```bash
   make dev
   # Ou manualmente:
   npx tailwindcss -i ./input.css -o ./static/output.css
   go tool templ generate && go build .
   ./finances
   ```

3. Acesse via browser: `http://localhost:7070`

---

## 🗄️ Dicionário de Dados (Modelagem)

Abaixo está o mapeamento detalhado das principais entidades da aplicação, seus propósitos e tipos de dados físicos refletidos pelo GORM no SQLite.

### 1. Entidades Base
*   **`account` (Conta Financeira)**
    *   `id` (uint): Chave primária.
    *   `name` (string/varchar): Nome da conta.
    *   `account_type` (string): Enum(`checking`, `savings`, `credit_card`, `cash`, `investment`, `wallet`).
    *   `current_balance` (float64/decimal): Saldo real disponível (usado para contas que não são de crédito).
    *   `credit_limit_total` (float64/decimal): Teto estipulado de limite de crédito real.
    *   `credit_used` (float64/decimal): Lotação atual do limite provinda de faturas em aberto ou compras não pagas.
    *   `credit_card_closing_day` e `due_day` (int): Configurações temporais exclusivas para cartões.

*   **`managed_person` (Pessoa Gerenciada)**
    *   `id` (uint): Chave primária.
    *   `name` (string): Identificador do sub-usuário gerenciado no sistema multitenant.

### 2. Transacional e Compras
*   **`financial_transaction` (Transação Financeira)**
    *   `id` (uint): PK. Entidade material onipresente em qualquer movimentação.
    *   `account_id` (uint): Conta a qual a transação pertence diretamente.
    *   `transaction_type` (string): Enum(`income`, `expense`, `transfer`, `purchase`, `purchase_credit`, `invoice_payment`).
    *   `amount` (float64/decimal): O valor final da operação.
    *   `competence_month` e `competence_year` (int): A referência fiscal de alocação da despesa.

*   **`purchase` (Compra Base)**
    *   `financial_transaction_id` (uint): Relacionamento 1:1 com a base transacional.
    *   `total_amount` (float64): Valor da nota.
    *   `merchant_id` (uint/FK): Onde a compra foi efetuada.

*   **`purchase_payment` (Forma de Pagamento da Compra)**
    *   `purchase_id` (uint): Relacionada.
    *   `payment_method_type` (string): Enum(`credit_card`, `pix`, `cash`, etc).
    *   `financial_account_id` (uint/FK): Nulo se for crédito de cartão; preenchido se pagou via caixa/banco.
    *   `credit_card_id` (uint/FK): Nulo se for dinheiro; preenchido se envolve limite de crédito.
    *   `installment_count` (int): Quantidade de parcelas (1 para transações à vista).

### 3. Faturamento e Parcelamento (Crédito)
*   **`credit_card_installment_plan` (Plano Pai de Parcelamento)**
    *   `credit_card_id` (uint)
    *   `purchase_financial_transaction_id` (uint)
    *   `total_amount` (float64) e `installment_count` (int)
    *   `first_invoice_year` e `first_invoice_month` (int): Define o compasso zero de faturamento.

*   **`credit_card_installment` (Parcela Filha)**
    *   `installment_plan_id` (uint/FK)
    *   `invoice_id` (uint/FK): Associa a parcela a uma fatura gerada estritamente para o mês dela.
    *   `amount` (float64) e `status` (string).

*   **`credit_card_invoice` (Fatura de Cartão)**
    *   `credit_card_id` (uint/FK)
    *   `competence_month` e `competence_year` (int)
    *   `total_amount`, `paid_amount`, `remaining_amount` (float64): Rastreamento em tempo real do passivo do mês.
    *   `status` (string): Enum(`open`, `partially_paid`, `paid`, `overdue`).

*   **`credit_card_invoice_item` (Item Descritivo de Fatura)**
    *   `invoice_id` (uint/FK)
    *   `entry_type` (string): `single_purchase` ou `installment`.
    *   `amount` (float64). Visor material para o Frontend.

*   **`invoice_payment` (Recibo de Pagamento de Fatura)**
    *   `invoice_id` (uint/FK)
    *   `financial_transaction_id` (uint/FK): Vínculo com a transação de "saída" que de fato abateu o saldo do banco emissor do pagamento.

### 4. Categorização e Regras
*   **`category` (Categoria)**
    *   `id` (uint)
    *   `parent_id` (uint/FK): Para sub-categorias hirárquicas.
    *   `name` (string): Nome da categoria (ex: "Moradia", "Lazer").
    *   `kind` (string): Enum(`income`, `expense`, `transfer`).
    *   `color` e `icon` (string): UI branding.

*   **`merchant` (Comerciante)**
    *   `id` (uint)
    *   `name` (string)
    *   `merchant_type` (string): Classificação geral (ex: `supermarket`, `pharmacy`).
    *   `notes` (text): Informações ou endereços do estabelecimento.

*   **`tag` e `transaction_tag` (Tags)**
    *   `tag.name` (string)
    *   `transaction_tag.financial_transaction_id` e `tag_id`: Pivot table para marcação dinâmica e análise N:N em transações.

*   **`recurring_rule` (Regra de Recorrência)**
    *   `managed_person_id` e `account_id` (uint/FK): Dono e Conta débito padrão.
    *   `category_id` (uint/FK)
    *   `description` e `amount` (string, float64): Dados fixos da despesa/receita gerada.
    *   `transaction_type` (string)
    *   `frequency_type` (string): `daily`, `weekly`, `monthly`, `yearly`.
    *   `interval_value` (int): A cada "N" (ex: a cada 2 frequency_type).
    *   `start_date` e `end_date` (date): Vigência temporal da assinatura.

### 5. Produtos e Compras Físicas
*   **`product_category` (Categoria de Produto)**
    *   `name` (string) e `parent_id` (uint/FK): Árvore de famílias e mercadorias organizacionais para estoques ou análises.

*   **`product` (Produto Padrão)**
    *   `product_category_id` (uint/FK)
    *   `default_unit_id` e `reference_unit_id` (uint/FK): Referência matemática para homogeneizar preços em ML, Gramas ou Caixas.
    *   `name`, `brand` e `barcode` (string)
    *   `package_size_in_reference_unit` (float64): Fator de macro-preço.

*   **`purchase_item` (Item Escaneado/Comprado)**
    *   `purchase_id` e `product_id` (uint/FK)
    *   `purchased_unit_id` e `reference_unit_id` (uint/FK)
    *   `description_snapshot` e `brand_snapshot` (string): Freeze do nome do produto evitando distorção no histórico caso o produto principal altere o nome no futuro.
    *   `quantity` e `quantity_in_reference_unit` (float64): Conversão matemática para cálculos estatísticos independentes da embalagem de momento.
    *   `unit_price`, `total_price` e `discount_amount` (float64/decimal)

*   **`product_price_alert_config` (Alerta de Preços)**
    *   `product_id` e `managed_person_id` (uint/FK)
    *   `target_price_per_reference_unit` (float64): Alvo numérico monetário baseado na unidade de medida contínua e perfeita do produto (ex: Preço por ML).
    *   `comparison_mode` (string): Tipo do alarme (ex: `below_target`, `below_avg_last_3`).

### 6. Unidades e Medidas
*   **`unit_group` (Grupo Padrão e de Grandeza)**
    *   `code` e `base_symbol` (string): Ex: `volume` (`ml`), `weight` (`g`).

*   **`unit` (Unidade Derivada ou Absoluta)**
    *   `unit_group_id` (uint/FK)
    *   `code` e `symbol` (string): Ex: `l` para Litro, `kg` para Quilo.
    *   `to_base_factor` (float64): Ex: `1000` para Litro, converte automaticamente em sua unidade ancestral (ml).
    *   `is_base_unit` (bool): Raiz do multiplicador.
