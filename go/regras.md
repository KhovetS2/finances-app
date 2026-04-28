---

# Documento de Alterações — Sistema de Finanças Pessoais com Compras, Cartões e Faturas

## Objetivo

Evoluir o sistema financeiro para suportar:

* cadastro de usuários/pessoas gerenciadas;
* contas com **saldo real disponível**;
* cartões com **limite de crédito total** e **crédito consumido/livre**;
* cadastro unificado de **compras** e **transações financeiras**;
* compras com detalhamento opcional de produtos;
* compras à vista descontando do saldo real da conta;
* compras no crédito abatendo do crédito disponível do cartão;
* sistema de **faturas mensais por cartão**, baseado em **fechamento** e **vencimento**;
* compras parceladas distribuídas nas faturas futuras;
* pagamento de fatura gerando transação financeira real e liberando crédito consumido;
* dashboard com visão consolidada de saldos e cartões;
* tela para visualização de faturas por mês de cada cartão.

---

# 1. Princípios de Negócio

## 1.1. Separação conceitual obrigatória

O sistema deve separar claramente:

1. **Saldo real da conta**
   - dinheiro disponível naquele momento;
   - usado para compras à vista, transferências e pagamentos de fatura.

2. **Crédito do cartão**
   - limite do cartão;
   - compras no crédito não reduzem o saldo real imediatamente;
   - compras no crédito reduzem o crédito livre.

3. **Fatura**
   - acumula compras no crédito pertencentes a um período;
   - quando a fatura é paga, aí sim ocorre saída real de dinheiro de uma conta.

4. **Compra**
   - evento comercial;
   - pode conter produtos;
   - pode ser paga à vista ou no crédito;
   - detalhamento de produtos é opcional.

---

# 2. Regras de Negócio

## 2.1. Contas bancárias / saldo real

Cada conta financeira deve possuir:

- saldo atual real (`current_balance`);
- instituição/banco;
- tipo da conta.

Esse saldo representa o dinheiro disponível real.

### Regras

- compras à vista com PIX, débito, dinheiro ou transferência devem reduzir esse saldo imediatamente;
- entradas financeiras devem aumentar esse saldo;
- pagamento de fatura deve reduzir esse saldo.

---

## 2.2. Cartões de crédito

Cada cartão deve possuir:

- limite total (`credit_limit_total`);
- crédito consumido (`credit_used`);
- crédito livre (`credit_available`);
- dia de fechamento;
- dia de vencimento;
- vínculo com uma conta/pessoa;
- instituição/banco.

### Fórmula

- `credit_available = credit_limit_total - credit_used`

### Regras

- compra no crédito reduz `credit_available` e aumenta `credit_used`;
- pagamento de fatura reduz `credit_used`;
- pagamento parcial libera apenas o valor efetivamente pago;
- compras parceladas consomem o crédito total da compra no momento da compra, não apenas o valor da parcela.

---

## 2.3. Compras

A tela de cadastro deve ser única para compra/transação.

Ela deve permitir:

- cadastrar entrada;
- cadastrar saída;
- cadastrar compra;
- escolher forma de pagamento;
- opcionalmente detalhar produtos.

### Regras para compra

- o usuário informa valor total da compra;
- pode ou não detalhar os produtos;
- se detalhar produtos, a soma dos itens pode ser:
  - validada contra o valor total, ou
  - permitida com pequena divergência configurável, ou
  - usada apenas como referência, dependendo da estratégia escolhida.

---

## 2.4. Compras à vista

Formas de pagamento:

- PIX
- débito
- dinheiro
- transferência
- boleto à vista

### Regras

- gera uma saída financeira real;
- reduz imediatamente o saldo da conta usada;
- se houver produtos, eles são vinculados à compra.

---

## 2.5. Compras no crédito

Formas:

- cartão de crédito à vista
- cartão de crédito parcelado

### Regras

- não reduz o saldo real da conta no momento da compra;
- reduz imediatamente o crédito disponível do cartão pelo valor total da compra;
- a compra deve ser vinculada a uma fatura mensal de cartão;
- se parcelada, cada parcela deve ser vinculada a uma fatura futura.

---

## 2.6. Faturas

Cada cartão deve possuir faturas mensais.

A fatura deve ser formada com base em:

- dia de fechamento;
- dia de vencimento;
- compras à vista no crédito;
- parcelas de compras parceladas que caiam naquela competência.

### Regras

- a compra deve entrar na fatura correta com base na data da compra e no fechamento;
- parcelas futuras devem ser distribuídas automaticamente nas faturas correspondentes;
- fatura possui status:
  - `open`
  - `closed`
  - `paid`
  - `partially_paid`
  - `overdue`

---

## 2.7. Pagamento de fatura

Quando o usuário pagar a fatura:

- o sistema deve gerar uma transação financeira de saída real;
- a conta de pagamento deve ser obrigatória;
- o saldo da conta deve ser reduzido;
- o crédito consumido do cartão deve ser liberado no valor pago.

### Regras

- pagamento total da fatura:
  - fatura vira `paid`;
  - libera o total correspondente no crédito usado.

- pagamento parcial:
  - fatura vira `partially_paid`;
  - libera apenas o valor pago;
  - mantém saldo pendente.

---

# 3. Fluxo de Interface

## 3.1. Tela de cadastro de compra / transação

Deve existir **uma única tela principal** para lançamento, com comportamento dinâmico.

## Tipos possíveis

- entrada financeira
- saída financeira
- compra

---

## 3.2. Campos gerais

### Para todos os lançamentos

- pessoa/usuário gerenciado
- data
- descrição
- categoria
- observações
- valor

---

## 3.3. Quando o tipo for “compra”

Mostrar:

- estabelecimento/merchant
- valor total da compra
- forma de pagamento
- detalhamento opcional de produtos
- campo para parcelamento se pagamento for crédito

---

## 3.4. Produtos da compra

O detalhamento de produtos deve ser opcional.

Para cada item:

- selecionar produto existente ou cadastrar novo
- descrição livre
- marca
- quantidade
- unidade
- preço pago
- valor total do item
- observação opcional

### Regras

- o cadastro dos produtos não é obrigatório;
- a compra deve poder ser salva apenas com valor total.

---

## 3.5. Quando a forma de pagamento for à vista

Exibir:

- conta de origem do dinheiro

Ao salvar:

- criar compra;
- criar transação financeira de saída;
- atualizar saldo da conta.

---

## 3.6. Quando a forma de pagamento for crédito

Exibir:

- cartão
- parcelado? sim/não
- quantidade de parcelas, se aplicável

Ao salvar:

- criar compra;
- criar itens, se informados;
- criar vínculo com cartão;
- consumir limite do cartão;
- criar/atualizar fatura;
- distribuir parcelas nas faturas futuras, se necessário.

---

# 4. Dashboard Principal

## 4.1. Bloco de saldo total

Mostrar:

- soma dos saldos reais de todas as contas

### Accordion

Ao expandir:

- listar cada banco/conta
- mostrar saldo individual por conta

---

## 4.2. Bloco de crédito consolidado

Mostrar gráfico de círculo / donut com:

- crédito total
- crédito consumido
- crédito livre

### Accordion

Ao expandir:

- listar por banco/cartão:
  - nome do cartão
  - crédito total
  - crédito usado
  - crédito livre

---

## 4.3. Blocos adicionais recomendados

Sugestões:

- próximas faturas a vencer;
- valor total de faturas em aberto;
- compras recentes;
- gastos do mês;
- entradas do mês.

---

# 5. Tela de Faturas

Deve existir uma tela dedicada para visualizar faturas por mês de cada cartão.

## Filtros

- cartão
- mês/ano
- status da fatura

## Exibição

Para cada fatura:

- cartão
- competência
- fechamento
- vencimento
- valor total
- valor pago
- valor pendente
- status

## Ao abrir detalhes da fatura

Mostrar:

- compras à vista no crédito incluídas
- parcelas incluídas
- totais
- histórico de pagamentos

## Ações

- registrar pagamento
- registrar pagamento parcial
- visualizar origem das compras
- navegar para compra original

---

# 6. Alterações de Modelagem de Dados

A modelagem anterior deve ser ajustada para refletir a nova semântica.

---

## 6.1. Entidades principais

### `managed_person`

Representa a pessoa gerenciada.

### `financial_account`

Representa conta com saldo real.
Campos principais:

- `id`
- `managed_person_id`
- `name`
- `institution_name`
- `account_type`
- `current_balance`
- `currency_code`
- `is_active`
- timestamps

---

### `credit_card_account`

Representa cartão de crédito.
Campos principais:

- `id`
- `managed_person_id`
- `name`
- `institution_name`
- `credit_limit_total`
- `credit_used`
- `closing_day`
- `due_day`
- `is_active`
- timestamps

Campo derivado:

- `credit_available = credit_limit_total - credit_used`

---

### `category`

Categorias financeiras.

---

### `merchant`

Local da compra.

---

### `financial_transaction`

Agora deve representar **movimentações reais de caixa** e outras movimentações financeiras explícitas.

Campos sugeridos:

- `id`
- `managed_person_id`
- `financial_account_id` nullable
- `transaction_type` (`income`, `expense`, `transfer`, `invoice_payment`, `adjustment`)
- `origin_type` (`manual`, `purchase_cash`, `invoice_payment`, `recurring`, `adjustment`, `import`)
- `category_id`
- `description`
- `amount`
- `transaction_date`
- `competence_year`
- `competence_month`
- `status`
- `notes`
- timestamps

### Regra

Compra no crédito **não gera automaticamente** saída de caixa no momento da compra.

---

### `purchase`

Representa o evento comercial.

Campos sugeridos:

- `id`
- `managed_person_id`
- `merchant_id`
- `purchase_date`
- `total_amount`
- `purchase_type` (`cash`, `credit_card`)
- `category_id`
- `description`
- `notes`
- timestamps

---

### `purchase_payment`

Tabela de vínculo do pagamento da compra.

Campos sugeridos:

- `id`
- `purchase_id`
- `payment_method_type` (`pix`, `debit_card`, `cash`, `bank_transfer`, `boleto`, `credit_card`)
- `financial_account_id` nullable
- `credit_card_account_id` nullable
- `amount`
- `installment_count`
- `is_installment`
- timestamps

### Regra

- à vista: aponta para `financial_account`
- crédito: aponta para `credit_card_account`

---

### `purchase_item`

Itens opcionais da compra.

Campos sugeridos:

- `id`
- `purchase_id`
- `product_id` nullable
- `description_snapshot`
- `brand_snapshot`
- `quantity`
- `purchased_unit_id`
- `reference_unit_id`
- `quantity_in_reference_unit`
- `unit_price`
- `total_price`
- `discount_amount`
- `price_per_reference_unit`
- timestamps

---

### `product`

Cadastro do produto.

---

### `unit_group`

Grupo de unidade.

---

### `unit`

Unidade normalizada.

---

### `credit_card_invoice`

Representa a fatura de um cartão por competência.

Campos sugeridos:

- `id`
- `credit_card_account_id`
- `competence_year`
- `competence_month`
- `closing_date`
- `due_date`
- `total_amount`
- `paid_amount`
- `remaining_amount`
- `status`
- timestamps

### Regra

Uma fatura por cartão por competência.

---

### `credit_card_invoice_item`

Itens que compõem a fatura.

Campos sugeridos:

- `id`
- `invoice_id`
- `purchase_id`
- `installment_plan_id` nullable
- `installment_number` nullable
- `description`
- `amount`
- `entry_type` (`single_purchase`, `installment`)
- `purchase_date`
- timestamps

---

### `credit_card_installment_plan`

Plano de parcelamento.

Campos sugeridos:

- `id`
- `purchase_id`
- `credit_card_account_id`
- `total_amount`
- `installment_count`
- `first_invoice_year`
- `first_invoice_month`
- timestamps

---

### `credit_card_installment`

Parcelas individuais.

Campos sugeridos:

- `id`
- `installment_plan_id`
- `installment_number`
- `invoice_id`
- `amount`
- `status` (`pending`, `invoiced`, `paid`)
- timestamps

---

### `invoice_payment`

Histórico de pagamento de fatura.

Campos sugeridos:

- `id`
- `invoice_id`
- `financial_transaction_id`
- `financial_account_id`
- `paid_amount`
- `payment_date`
- `notes`
- timestamps

---

# 7. Regras de Atualização de Saldo e Crédito

## 7.1. Compra à vista

Ao salvar:

- criar `purchase`
- criar `purchase_payment`
- criar `financial_transaction`
- decrementar `financial_account.current_balance`

---

## 7.2. Compra no crédito à vista

Ao salvar:

- criar `purchase`
- criar `purchase_payment`
- atualizar `credit_card_account.credit_used += total_amount`
- localizar ou criar `credit_card_invoice`
- inserir item em `credit_card_invoice_item`

---

## 7.3. Compra parcelada no crédito

Ao salvar:

- criar `purchase`
- criar `purchase_payment`
- criar `credit_card_installment_plan`
- criar `credit_card_installment` para cada parcela
- atualizar `credit_card_account.credit_used += total_amount`
- distribuir parcelas nas faturas futuras
- inserir itens em `credit_card_invoice_item`

---

## 7.4. Pagamento de fatura

Ao pagar:

- criar `financial_transaction` com `transaction_type = invoice_payment`
- reduzir `financial_account.current_balance`
- aumentar `credit_card_invoice.paid_amount`
- recalcular `remaining_amount`
- atualizar status da fatura
- reduzir `credit_card_account.credit_used` pelo valor pago

### Observação

Não liberar mais crédito do que o efetivamente pago.

---

# 8. Regras de Cálculo de Fatura

## 8.1. Determinação da fatura correta

A data da compra deve ser comparada ao dia de fechamento do cartão.

Exemplo:

- fechamento dia 20
- compra dia 18 → entra na fatura com vencimento mais próximo
- compra dia 25 → entra na próxima fatura

---

## 8.2. Parcelamento

A primeira parcela deve cair na primeira fatura correspondente após a compra, conforme regra do cartão.

As parcelas seguintes devem ser distribuídas mês a mês.

---

# 9. Alterações de Backend

## 9.1. Serviços novos/alterados

### `AccountService`

Responsável por:

- criar/editar contas com saldo;
- atualizar saldo real.

### `CreditCardService`

Responsável por:

- criar/editar cartões;
- atualizar limite;
- controlar crédito usado/livre.

### `PurchaseService`

Responsável por:

- cadastro unificado de compra;
- gravação de produtos opcionais;
- roteamento por forma de pagamento.

### `InvoiceService`

Responsável por:

- localizar/criar faturas mensais;
- adicionar itens à fatura;
- distribuir parcelamentos;
- recalcular totais.

### `InvoicePaymentService`

Responsável por:

- registrar pagamento de fatura;
- gerar transação financeira;
- liberar crédito usado.

### `DashboardService`

Responsável por:

- saldo consolidado;
- saldos por conta;
- crédito consolidado;
- crédito por cartão;
- próximas faturas.

---

## 9.2. Fluxo transacional no backend

Operações de compra e pagamento de fatura devem ocorrer em transação de banco.

### Compra à vista

Tudo deve ser atômico:

- compra
- itens
- payment
- transaction
- update saldo

### Compra no crédito

Tudo deve ser atômico:

- compra
- itens
- payment
- update crédito usado
- criar/atualizar fatura
- criar parcelas, se houver

### Pagamento de fatura

Tudo deve ser atômico:

- transaction
- update saldo conta
- update fatura
- update crédito usado
- histórico do pagamento

---

# 10. Alterações de Interface

## 10.1. Cadastro de conta

Adicionar:

- saldo atual real

## 10.2. Cadastro de cartão

Adicionar:

- limite total
- fechamento
- vencimento

## 10.3. Tela de lançamento

Transformar em tela unificada:

- entrada
- saída
- compra

## 10.4. Tela de compra

Campos condicionais por forma de pagamento.

## 10.5. Dashboard

Adicionar:

- card de saldo total
- accordion por conta/banco
- gráfico donut de crédito
- accordion por cartão
- bloco de próximas faturas

## 10.6. Tela de faturas

Adicionar:

- listagem por cartão/mês
- detalhes da fatura
- ação de pagar fatura

---

# 11. Consultas / Visões necessárias

## Dashboard

- soma de `financial_account.current_balance`
- soma de `credit_card_account.credit_limit_total`
- soma de `credit_card_account.credit_used`
- soma de crédito livre

## Fatura por cartão/mês

- total da fatura
- valor pago
- valor pendente
- itens da fatura

## Cartões

- crédito total
- crédito usado
- crédito livre

## Histórico de compra

- compras por pessoa
- compras por estabelecimento
- compras com ou sem itens

## Produtos

- histórico de preço por produto
- comparação por período

---

# 12. Decisões de UX obrigatórias

1. Não separar “criar transação” e “registrar parcelamento” em fluxos desconectados para compra no cartão.
2. O usuário deve registrar a compra em **uma única tela**.
3. O sistema deve abstrair a complexidade interna.
4. Compra no crédito não pode aparentar reduzir o saldo real imediatamente.
5. O dashboard deve separar claramente:
   - saldo real
   - crédito consumido
   - crédito livre
   - faturas

---

# 13. Sugestões adicionais

## 13.1. Validações

- impedir saldo negativo se essa for a regra desejada;
- impedir compra no crédito acima do crédito livre;
- impedir pagamento de fatura acima do saldo da conta, se desejado;
- impedir pagamento acima do valor pendente da fatura.

## 13.2. Auditoria

Recomenda-se logar:

- criação/edição de compra;
- criação/edição de fatura;
- pagamento de fatura;
- alteração de saldo;
- alteração de limite de cartão.

## 13.3. Estados derivados no frontend

Mostrar sempre:

- saldo disponível;
- crédito livre;
- faturas abertas;
- próximos vencimentos.

---

# 14. Prompt de Implementação

Use o texto abaixo como prompt-base de implementação:

```md
Quero refatorar o sistema financeiro para suportar contas com saldo real, cartões com limite de crédito, compras à vista, compras no crédito, faturas mensais e pagamento de faturas.

Regras principais:

1. Cada conta financeira deve ter saldo real atual.
2. Cada cartão deve ter limite total, crédito usado, crédito livre, dia de fechamento e dia de vencimento.
3. Compras à vista devem reduzir imediatamente o saldo da conta usada.
4. Compras no crédito não devem reduzir o saldo real no momento da compra.
5. Compras no crédito devem reduzir imediatamente o crédito livre e aumentar o crédito usado pelo valor total da compra.
6. O sistema deve ter faturas mensais por cartão.
7. A fatura deve acumular compras no crédito do período e parcelas de compras parceladas.
8. Pagamento de fatura deve gerar transação financeira real de saída, reduzir saldo da conta pagadora e liberar o crédito usado no valor pago.
9. O cadastro de compra deve ocorrer em uma única tela, sem separar manualmente transação e parcelamento.
10. O detalhamento dos produtos comprados deve ser opcional.
11. O dashboard deve mostrar:

- soma dos saldos reais de todas as contas;
- accordion com saldo por conta/banco;
- gráfico donut com crédito total, usado e livre;
- accordion com dados de cada cartão;
- próximas faturas.

12. Deve existir uma tela para visualizar faturas por mês de cada cartão.
13. A modelagem deve conter entidades equivalentes a:

- managed_person
- financial_account
- credit_card_account
- category
- merchant
- financial_transaction
- purchase
- purchase_payment
- purchase_item
- product
- unit_group
- unit
- credit_card_invoice
- credit_card_invoice_item
- credit_card_installment_plan
- credit_card_installment
- invoice_payment

14. O backend deve ser transacional e garantir consistência de saldo, crédito e fatura.
15. A UI deve ser orientada a simplicidade de uso, ocultando a complexidade interna de modelagem.

Implemente backend, modelagem e interface com base nessas regras.
```

---

# 15. Ordem sugerida de implementação

## Fase 1

- refatorar modelo de contas e cartões;
- adicionar saldo real e limite de crédito;
- criar estrutura de fatura.

## Fase 2

- refatorar tela de lançamento unificada;
- implementar compra à vista;
- implementar compra no crédito à vista.

## Fase 3

- implementar parcelamento;
- distribuir parcelas nas faturas.

## Fase 4

- implementar pagamento de fatura;
- integrar liberação de crédito.

## Fase 5

- dashboard consolidado;
- tela de faturas;
- refinamentos de UX.

---
