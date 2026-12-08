<template>
  <v-card flat>
    <v-card-title class="d-flex align-center pe-2">
      <v-icon icon="mdi-list-box-outline"></v-icon> &nbsp;
        Topic: {{ name }}
      <v-spacer></v-spacer>
        Message number: {{ number }}
      <v-spacer></v-spacer>
      <v-tooltip text="Refresh" location="bottom">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" icon="mdi-refresh" size="small" @click="refresh"></v-btn>&nbsp;&nbsp;
        </template>
      </v-tooltip>
      <v-dialog v-model="dialog" max-width="500" >
        <template v-slot:activator="{ props: activatorProps }">
          <v-btn color="red-darken-4" variant="outlined" v-bind="activatorProps">Delete This Topic</v-btn>
        </template>

        <v-card
          text="This Topic will be deleted, and will lost all data in the Topic."
          :title="'Really delete Topic [' + name + '] ?'" 
        >
          <template v-slot:prepend>
            <v-icon color="red" icon="mdi-alert"></v-icon>
          </template>
          <template v-slot:actions>
            <v-spacer></v-spacer>
            <v-btn border @click="dialog = false">Cancel</v-btn>&nbsp;
            <v-btn border color="red-darken-4" @click="deleteTopic">Delete</v-btn>
          </template>
        </v-card>

      </v-dialog>
    </v-card-title>

    <v-table fixed-header density="compact" hover>
      <thead>
        <tr>
          <th class="text-left">
            Partition ID
          </th>
          <th class="text-left">
            Leader
          </th>
          <th class="text-left">
            First Offset
          </th>
          <th class="text-left">
            Last Offset
          </th>
          <th class="text-left">
            Size
          </th>
          <th class="text-left">
            Replicas
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="item in partitions"
          :key="item.id"
        >
          <td>{{ item.id }}</td>
          <td>{{ item.leader.host }}:{{ item.leader.port }}</td>
          <td>{{ item.first_offset }}</td>
          <td>{{ item.last_offset }}</td>
          <td>{{ item.number }}</td>
          <td><pre>{{ printReplicas(item.replicas) }}</pre></td>
        </tr>
      </tbody>
    </v-table>

    <v-snackbar v-model="snackbar" timeout=4000 :color="snackcolor" elevation="24">
      {{ snacktext }}
      <template v-slot:actions>
        <v-btn color="grey" variant="text" @click="snackbar = false">Close</v-btn>
      </template>
    </v-snackbar>
  </v-card>
</template>

<script setup lang="ts">
import { defineProps, onMounted, ref } from "vue";
import { DeleteTopic, GetTopicPartition } from "../wailsjs/go/backend/KafkaTool";
import { backend } from "../wailsjs/go/models";


const { name } = defineProps(['name']) // 可以简写 解构
let number = ref(0);
let partitions = ref<backend.Partition[]>([]);
let dialog = ref(false);
let snackbar = ref(false);
let snacktext = '';
let snackcolor = 'deep-purple-darken-4';

onMounted(() => {
  refresh();
});

const refresh = () => {
  let loading = new backend.Partition('{"leader": {"host": "loading...", "port": 0}, "replicas": []}');
  partitions.value = [loading];

  GetTopicPartition(name).then((items: Array<backend.Partition>) => {
    // console.log('Kafkatool.GetTopicPartition ', items);
    partitions.value = items;
    number.value = 0;
    var total = 0;
    for(var i = 0, l = items.length; i < l; i++) {
      total = total + items[i].number;
    }
    number.value = total;
  }).catch((err: string) => {
    showSnackBar('GetTopicPartition failed: ' + err, false);
    loading.leader.host = err;
    partitions.value = [loading];
    number.value = 0;
  });
};

const printReplicas = (replicas: Array<backend.Broker>): string => {
  var s = '';
  for (var i=0,l=replicas.length; i<l; i++) {
    if (i > 0) {
      s += '\n';
    }
    s += 'ID ' + replicas[i].id + ', ' + replicas[i].host + ':' + replicas[i].port;
  }
  return s;
}

const deleteTopic = () => {
  DeleteTopic(name).then(() => {
    showSnackBar('delete topic ' + name + ' success!', false);
    dialog.value = false;
  }).catch((err: string) => {
    showSnackBar('delete topic ' + name + ' failed: ' + err, false);
  });
}

const showSnackBar = (text: string, success: boolean) => {
    snackbar.value = false;
    snacktext = text;
    snackcolor = success ? 'deep-purple-darken-4' : 'deep-orange-darken-3';
    snackbar.value = true;
}
</script>
