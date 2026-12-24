package id.mypos.app

import java.util.UUID

/**
 * One offline operation waiting to reach the server. The client operation
 * id is generated on the device and doubles as the server idempotency key,
 * so retrying after a network drop, app restart, or device reboot never
 * creates a duplicate sale. The queue is bound to one website and one
 * device; switching brand or website never moves queued operations.
 */
data class OutboxOperation(
    val clientOperationId: String = UUID.randomUUID().toString(),
    val websiteId: String,
    val type: String,
    val payloadJson: String,
    val createdAtMillis: Long = System.currentTimeMillis(),
    val status: Status = Status.QUEUED,
    val reason: String = "",
) {
    enum class Status { QUEUED, ACCEPTED, CONFLICT, REJECTED, DISCARDED }
}

/**
 * In-memory outbox contract. The production store persists these rows in a
 * local database and drains them with WorkManager when connectivity
 * returns, in creation order so stock movements keep their sequence.
 */
class SyncOutbox(private val websiteId: String) {
    private val operations = mutableListOf<OutboxOperation>()

    fun enqueue(type: String, payloadJson: String): OutboxOperation {
        val operation = OutboxOperation(websiteId = websiteId, type = type, payloadJson = payloadJson)
        operations += operation
        return operation
    }

    fun pending(): List<OutboxOperation> =
        operations.filter { it.status == OutboxOperation.Status.QUEUED }
            .sortedBy { it.createdAtMillis }

    fun conflicts(): List<OutboxOperation> =
        operations.filter { it.status == OutboxOperation.Status.CONFLICT }

    /** Applies the server outcome for one operation. Conflicts stay visible
     *  for a human decision; they are never overwritten silently. */
    fun applyResult(clientOperationId: String, serverStatus: String, reason: String) {
        val index = operations.indexOfFirst { it.clientOperationId == clientOperationId }
        if (index < 0) return
        val status = when (serverStatus) {
            "accepted" -> OutboxOperation.Status.ACCEPTED
            "conflict" -> OutboxOperation.Status.CONFLICT
            "discarded" -> OutboxOperation.Status.DISCARDED
            else -> OutboxOperation.Status.REJECTED
        }
        operations[index] = operations[index].copy(status = status, reason = reason)
    }
}

/** Builds the JSON body for POST /api/v1/websites/{id}/sync/batch. */
fun syncBatchJson(deviceId: String, operations: List<OutboxOperation>): String {
    val items = operations.joinToString(",") { operation ->
        """{"client_operation_id":"${operation.clientOperationId}","type":"${operation.type}","payload":${operation.payloadJson}}"""
    }
    return """{"device_id":"$deviceId","operations":[$items]}"""
}
