#Understand unpriced calls and cost estimation

<!-- markdownlint-configure-file { "MD013": { "tables": false } } -->

[Return to user guide](README.md)

AstrLink estimates the API price based on the usage returned by the upstream and the official price snapshot selected for the call. **This estimate does not equal provider actual billing and is not a substitute for billing. **

## How to convert when the usage is incomplete

When the usage details are missing, AstrLink will convert the usage reported by the upstream as follows:

| Situation | How to convert |
| ---------------------------------- | ---------------------------------- |
| The streaming response is interrupted and only part of the usage is obtained | Converted based on the reported usage, which may be lower than the actual deduction |
| The call failed or was canceled and no usage was reported by the upstream | Recorded as $0 |
| There is no distinction between 5-minute and 1-hour cache writes | All are converted according to the 5-minute cache write price |
| No audio usage details | All converted according to text price |
| There are cache hits and audio usage at the same time | Cache hits are converted according to the text cache price |
| The request does not indicate whether thinking is turned on | The price is calculated according to the price when thinking is not turned on |
| The usage of a certain item is greater than the total amount | Truncated by the total amount, for example, the cache hit is at most equal to the total input amount |

## Which calls are still unpriced

The following calls appear as "Unpriced" or "Partially Unpriced". The total amount does not include their fees, which may have been deducted by the provider:

- The price of this model cannot be found in the official price catalog. The price will be automatically replenished after the price catalog is updated.
- The call was successful, but the upstream did not return usage. For example, the OpenAI Chat streaming request was not enabled.
  `stream_options.include_usage`. The provider charges based on actual usage and AstrLink has no way of knowing the amount.

## Old records will be automatically compensated

At startup and every 5 minutes thereafter, AstrLink will recalculate the unpriced records left by the earlier version by calling the original price and usage snapshot according to the above rules, and include them in the repriced quantity (`revalued`). The calculated amount and the account number to which the record belongs remain unchanged.

Old records that failed or were canceled and have no usage depend on the request log to confirm the call results. Deleted records in the request log continue to be displayed as unpriced. When verifying actual expenses, refer to your provider bill.