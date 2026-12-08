<template>
  <v-card flat>
    <v-card-title class="d-flex align-center pe-2">
      <v-icon icon="mdi-list-box-outline"></v-icon> &nbsp;
        {{ card_title }}
      <v-spacer></v-spacer>
      <v-text-field
        v-model="search"
        label="Filter"
        prepend-inner-icon="mdi-filter-outline"
        variant="outlined"
        hide-details
        single-line
        density="compact"
        clearable
        ><v-tooltip activator="parent" location="bottom">
          Filter by keyword
        </v-tooltip>
      </v-text-field>&nbsp;
      <v-tooltip text="Refresh" location="bottom">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" icon="mdi-refresh" size="small" @click="refresh"></v-btn>
        </template>
      </v-tooltip>
    </v-card-title>

    <v-data-table
      v-model:sort-by="sortBy"
      :headers="headers"
      :items="versions"
      :search="search"
      :loading="loading"
      :items-per-page="-1"
      item-value="ApiKey"
      density="compact"
      hover
    >
    <template v-slot:item="{ item }">
      <tr :class="getRowClass(item)">
        <td>{{ item.ApiKey }}</td>
        <td>{{ item.ApiName }}</td>
        <td>{{ item.MinVersion }}</td>
        <td>{{ item.MaxVersion }}</td>
      </tr>
    </template>
    <template #bottom>
      <!-- Leave this slot empty to hide pagination controls -->
    </template>
    </v-data-table>
  </v-card>

  <v-snackbar v-model="snackbar" timeout=4000 :color="snackcolor" elevation="24">
    {{ snacktext }}
    <template v-slot:actions>
      <v-btn color="grey" variant="text" @click="snackbar = false">Close</v-btn>
    </template>
  </v-snackbar>
</template>


<script setup lang="ts">
import { defineProps, onMounted, reactive, ref } from "vue";
import { globalGetBroker } from "../datas/kafka";
import { ApiVersionNames } from "../wailsjs/go/backend/KafkaTool";
import { backend, kafka } from "../wailsjs/go/models";


let { title, broker_id } = defineProps(['title', 'broker_id']); // 可以简写 解构
let card_title = 'ApiVersions of ' + title + ' "' + broker_id + '"';
let broker = {} as backend.Broker;

const headers: Array<object> = [
  { title: 'ApiKey', align: 'start', sortable: true, key: 'ApiKey' },
  { title: 'ApiName', align: 'end', key: 'ApiName' },
  { title: 'MinVersion', align: 'end', key: 'MinVersion' },
  { title: 'MaxVersion', align: 'end', key: 'MaxVersion' },
];
let versions: Array<kafka.ApiVersionsResponseApiKey> = reactive([]);
let loading = ref(true);
let search = ref('');
const sortBy = ref<Array<{ key: string; order: 'asc' | 'desc' }>>([{ key: 'ApiKey', order: 'asc' }]);
let snackbar = ref(false);
let snacktext = '';
let snackcolor = 'deep-purple-darken-4';


onMounted(() => {
  const tmp = globalGetBroker(broker_id);
  if (tmp != null) broker = tmp;
  refresh();
});

const refresh = () => {
  loading.value = true;
  let broker_addr = broker.host + ':' + broker.port;
  card_title = 'ApiVersions of ' + title + ' "' + broker_addr + '"';

  ApiVersionNames(broker_addr).then((items: Array<kafka.ApiVersionsResponseApiKey>) => {
    // console.log('ApiVersionNames ', versions);
    versions = items;
    loading.value = false;
  }).catch((err: string) => {
    // console.error('Kafkatool.GetTopicConfig ', err);
    showSnackBar('get configs of ' + broker_addr + ' failed: ' + err, false);
    loading.value = false;
  });
}

const getRowClass = (row: kafka.ApiVersionsResponseApiKey) => {
  if (row.ApiName === "ApiVersions") {
    return 'highlight';
  }
  return '';
}

const showSnackBar = (text: string, success: boolean) => {
    snackbar.value = false;
    snacktext = text;
    snackcolor = success ? 'deep-purple-darken-4' : 'deep-orange-darken-3';
    snackbar.value = true;
}
</script>

<style>
/* 隔列变色 */
.v-table tbody tr td:nth-child(even) {
  background-color: rgba(250, 250, 250, 0.6);
}
.v-table tbody tr td:nth-child(odd) {
  background-color: rgba(244, 245, 245, 0.9);
}

/* 隔行变色 */
/* .v-table tbody tr:nth-child(even) {
  background-color: rgba(250, 250, 250, 0.55);
}

.v-table tbody tr:nth-child(odd) {
  background-color: rgba(244, 245, 245, 0.865);
} */

.highlight {
  background-color: rgba(180, 180, 4, 0.765);
}
</style>
