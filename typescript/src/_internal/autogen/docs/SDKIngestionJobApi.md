# SDKIngestionJobApi

All URIs are relative to *http://api.smritea.ai/api/v1*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getIngestionJob**](SDKIngestionJobApi.md#getingestionjob) | **GET** /api/v1/sdk/ingestion-jobs/{id} | Get an ingestion job |



## getIngestionJob

> PublicIngestionJobView getIngestionJob(xAppID, id)

Get an ingestion job

Get the coarse state of an ingestion job; a failed job carries a customer-safe error and a retryable flag

### Example

```ts
import {
  Configuration,
  SDKIngestionJobApi,
} from '';
import type { GetIngestionJobRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const config = new Configuration({ 
    // To configure API key authorization: ApiKeyAuth
    apiKey: "YOUR API KEY",
  });
  const api = new SDKIngestionJobApi(config);

  const body = {
    // string | App ID
    xAppID: xAppID_example,
    // string | Ingestion job ID
    id: id_example,
  } satisfies GetIngestionJobRequest;

  try {
    const data = await api.getIngestionJob(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **xAppID** | `string` | App ID | [Defaults to `undefined`] |
| **id** | `string` | Ingestion job ID | [Defaults to `undefined`] |

### Return type

[**PublicIngestionJobView**](PublicIngestionJobView.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | Ingestion job state |  -  |
| **400** | Invalid request |  -  |
| **401** | Unauthorized - invalid or missing API key |  -  |
| **404** | Ingestion job not found |  -  |
| **500** | Internal server error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

