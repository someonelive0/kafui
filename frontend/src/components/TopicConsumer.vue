<template>
  <v-card flat>
    <v-card-title class="d-flex align-center pe-2">
      <v-icon icon="mdi-list-box-outline"></v-icon> &nbsp;
        Consumer Group of {{ name }}
      <v-spacer></v-spacer>
        Number: {{ number }}
      <v-spacer></v-spacer>
      <v-tooltip text="Refresh" location="bottom">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" icon="mdi-refresh" size="small" @click="refresh"></v-btn>&nbsp;&nbsp;
        </template>
      </v-tooltip>
    </v-card-title>

    <v-table fixed-header density="compact" hover>
      <thead>
        <tr>
          <th class="text-left">
            Consumer Group
          </th>
          <th class="text-left">
            Partition ID
          </th>
          <th class="text-left">
            First Offset
          </th>
          <th class="text-left">
            Last Offset
          </th>
          <th class="text-left">
            Committed Offset
          </th>
          <th class="text-left">
            Last - Committed
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="item in group_offsets"
          :key="item.group"
        >
          <td>{{ item.group }}</td>
          <td>{{ item.partition }}</td>
          <td>{{ item.first_offset }}</td>
          <td>{{ item.last_offset }}</td>
          <td>{{ item.committed_offset }}</td>
          <td><p class="font-weight-black">
            {{ item.last_offset - item.committed_offset }}
          </p></td>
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
import { globalGroupNames } from "../datas/kafka";
import { GetTopicGroups } from "../wailsjs/go/backend/KafkaTool";
import { backend } from "../wailsjs/go/models";


const { name } = defineProps(['name']); // 可以简写 解构
let number = ref(0);
let group_offsets = ref<backend.GroupOffset[]>([]);
let snackbar = ref(false);
let snacktext = '';
let snackcolor = 'deep-purple-darken-4';

onMounted(() => {
  refresh();
});

const refresh = () => {
  let loading = new backend.GroupOffset('{"group": "loading..."}');
  group_offsets.value.push(loading);

  // console.log('refresh: ' + globalGroupNames.value.length + ', ' + globalGroupNames.value);
  GetTopicGroups(name, globalGroupNames.value).then((items: Array<backend.GroupOffset>) => {
    // console.log('Kafkatool.GetTopicGroups ', items);
    number.value = items.length;  // group_offsets.value.length;
    group_offsets.value = items;
    if (group_offsets.value.length == 0) {
      group_offsets.value = [new backend.GroupOffset('{"group": "No consumer group found"}')];
    }
  }).catch((err: string) => {
    showSnackBar('GetTopicGroups failed: ' + err, false);
    loading.group = err;
    group_offsets.value = [loading];
    number.value = 0;
  });
};

const showSnackBar = (text: string, success: boolean) => {
    snackbar.value = false;
    snacktext = text;
    snackcolor = success ? 'deep-purple-darken-4' : 'deep-orange-darken-3';
    snackbar.value = true;
}
</script>
