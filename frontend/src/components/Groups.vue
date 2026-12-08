<template>
  <v-container fluid class="pa-1 ma-1">
    <v-card flat>
      <v-card-title class="d-flex align-center pe-2">
        <v-icon icon="mdi-account-multiple"></v-icon> &nbsp;
        Consumer groups {{ local_groups.length }}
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
        ><v-tooltip activator="parent" location="bottom">Filter by keyword</v-tooltip>
        </v-text-field>&nbsp;
        <v-tooltip text="Refresh" location="bottom">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" icon="mdi-refresh" size="small" @click="refresh"></v-btn>&nbsp;
        </template>
      </v-tooltip>
    </v-card-title>

      <v-data-table density="compact"
        :headers="headers"
        :items="local_groups"
        :search="search"
        :items-per-page="-1"
        hover
      >
        <template v-slot:item="{ item }">
          <tr 
            @click="rowClicked(item)">
            <td>{{ item.name }}</td>
          </tr>
        </template>
        <template #bottom>
          <!-- Leave this slot empty to hide pagination controls -->
        </template>
      </v-data-table>
    </v-card>

  </v-container>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { useRouter } from 'vue-router';
import { globalGroupNames } from "../datas/kafka";
import { ListGroups } from "../wailsjs/go/backend/KafkaTool";


interface GroupItem {
  name: string;
}

const headers: Array<object> = [
  { title: 'Group Name', align: 'start', sortable: true, key: 'name' },
];
let search = ref('');
const router = useRouter(); 
let local_groups: Array<GroupItem> = reactive([]);

onMounted(() => {
  for (var i=0,len=globalGroupNames.value.length; i<len; i++) {
    local_groups[i] = {name: globalGroupNames.value[i]};
  }
});

const refresh = () => {
  ListGroups().then((items: Array<string>) => {
    globalGroupNames.value = items;
    for (var i=0,len=globalGroupNames.value.length; i<len; i++) {
      local_groups[i] = {name: globalGroupNames.value[i]};
    }
  }).catch((err: string) => {
    console.error('Kafkatool.ListGroups ', err);
  });
}

const rowClicked = (row: GroupItem) => {
  router.push({
    name: 'Group',
    query: { group: row.name }
  });
}

</script>
