# Add transactions with Apple Shortcuts

## Create a key

Open **Profile → API keys**, name the shortcut and select **Create key**. The full key is shown
only once. Transactions sent with it are saved to your profile. You can revoke it at any time.

## Set up the shortcut

1. Let the shortcut ask for a category, an account and an amount.
2. Add the action **Get Contents of URL** with the address
   `https://YOUR-DOMAIN/api/shortcut/transactions`, the method **POST** and a **JSON** body.
3. Add the header `Authorization` with the value `Bearer YOUR_API_KEY`.
4. Send this JSON:

```json
{
  "category": "Groceries",
  "account": "Cash",
  "amount": 12.50
}
```

| Field | Required | Meaning |
|---|---|---|
| `category` | yes | Name of an active income or expense category. It decides the type of the transaction. |
| `account` | yes | Name of an active cash or bank account. Upper and lower case do not matter. |
| `amount` | yes | A positive amount in EUR with at most two decimals. |
| `date` | no | `YYYY-MM-DD`. The default is today in the time zone of your profile. |
| `note` | no | Text of the transaction. |
| `type` | no | `income` or `expense`. It must match the category. |
| `requestId` | no | Your own ID. Sending the same one again does not create a duplicate. |

Transfers and investments cannot be added this way.

## Responses

| Status | Meaning |
|---|---|
| 201 | Saved. The response has `transaction`, `signedAmount`, `requestId` and `duplicate: false`. |
| 200 | This `requestId` was already saved. The response has the same transaction and `duplicate: true`. |
| 401 | The key is wrong or revoked. |
| 409 | This `requestId` was already used for a different transaction. |
| 422 | The type, category, account or amount is not valid. |

Send the key only over HTTPS and never put it in the address.

[Apple: API requests in Shortcuts](https://support.apple.com/guide/shortcuts/request-your-first-api-apd58d46713f/ios)
